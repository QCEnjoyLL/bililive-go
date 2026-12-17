package stages

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bililive-go/bililive-go/src/pipeline"
	"github.com/bililive-go/bililive-go/src/pkg/utils"
	"github.com/sirupsen/logrus"
)

// BurnSubtitlesStage 弹幕字幕烧录阶段
type BurnSubtitlesStage struct {
	config       pipeline.StageConfig
	codec        string
	crf          string
	preset       string
	deleteAss    bool
	deleteSource bool
	commands     []string
	logs         string
}

// NewBurnSubtitlesStage 创建弹幕字幕烧录阶段工厂
func NewBurnSubtitlesStage(config pipeline.StageConfig) (pipeline.Stage, error) {
	codec := config.GetStringOption(pipeline.OptionCodec, "libx264")
	crf := config.GetStringOption(pipeline.OptionCrf, "18")
	preset := config.GetStringOption(pipeline.OptionPreset, "medium")
	deleteAss := config.GetBoolOption(pipeline.OptionBurnDeleteAss, false)
	deleteSource := config.GetBoolOption(pipeline.OptionBurnDeleteSource, false)
	return &BurnSubtitlesStage{
		config:       config,
		codec:        codec,
		crf:          crf,
		preset:       preset,
		deleteAss:    deleteAss,
		deleteSource: deleteSource,
	}, nil
}

func (s *BurnSubtitlesStage) Name() string {
	return pipeline.StageNameBurnSubtitles
}

func (s *BurnSubtitlesStage) Execute(ctx *pipeline.PipelineContext, input []pipeline.FileInfo) ([]pipeline.FileInfo, error) {
	if len(input) == 0 {
		s.logs = "没有输入文件"
		return input, nil
	}

	ffmpegPath := ctx.FFmpegPath
	if ffmpegPath == "" {
		var err error
		ffmpegPath, err = utils.GetFFmpegPath(ctx.Ctx)
		if err != nil {
			s.logs = fmt.Sprintf("ffmpeg 不可用: %s", err.Error())
			return nil, fmt.Errorf("ffmpeg not available: %w", err)
		}
	}

	var output []pipeline.FileInfo

	for _, file := range input {
		// 只处理视频文件
		if file.Type != pipeline.FileTypeVideo {
			output = append(output, file)
			continue
		}

		// 检查文件是否存在
		if _, err := os.Stat(file.Path); os.IsNotExist(err) {
			s.logs += fmt.Sprintf("文件不存在: %s\n", file.Path)
			continue
		}

		// 查找同名 .ass 文件
		assPath := s.findAssFile(file.Path)
		if assPath == "" {
			// 无 ASS 文件，跳过，原样传递
			s.logs += fmt.Sprintf("未找到 ASS 字幕文件，跳过烧录: %s\n", filepath.Base(file.Path))
			output = append(output, file)
			continue
		}

		// 确定输出文件名（.mkv，按原始大小写后缀裁剪）
		rawExt := filepath.Ext(file.Path)
		base := strings.TrimSuffix(file.Path, rawExt)
		outputPath := base + ".mkv"

		// 如果输出路径与输入路径相同（已经是 .mkv），使用临时名
		if outputPath == file.Path {
			outputPath = base + ".burned.mkv"
		}

		// 临时文件路径
		dir := filepath.Dir(outputPath)
		baseName := filepath.Base(outputPath)
		tempFile := filepath.Join(dir, ".burning_"+baseName)

		ctx.Logger.Infof("烧录字幕: %s + %s -> %s", file.Path, filepath.Base(assPath), outputPath)

		// 构建 FFmpeg 命令
		escapedAssPath := escapeAssPath(assPath)
		vfArg := fmt.Sprintf("ass=%s", escapedAssPath)

		args := []string{
			"-i", file.Path,
			"-vf", vfArg,
			"-c:v", s.codec,
			"-crf", s.crf,
			"-preset", s.preset,
			"-c:a", "copy",
			"-y",
			tempFile,
		}

		ctx.Logger.Infof("烧录字幕 FFmpeg 命令: %s %s", ffmpegPath, strings.Join(args, " "))
		ctx.Logger.Infof("烧录字幕 ASS 路径: %s (原始: %s)", escapedAssPath, assPath)

		cmdStr := fmt.Sprintf("%s %s", ffmpegPath, strings.Join(args, " "))
		s.commands = append(s.commands, cmdStr)

		cmd := exec.CommandContext(ctx.Ctx, ffmpegPath, args...)
		var stderrBuf bytes.Buffer
		cmd.Stderr = &stderrBuf

		if err := cmd.Run(); err != nil {
			os.Remove(tempFile)
			stderrOutput := stderrBuf.String()
			s.logs += fmt.Sprintf("ffmpeg 烧录失败: %s - %s\n", file.Path, err.Error())
			s.logs += fmt.Sprintf("ffmpeg stderr: %s\n", stderrOutput)
			ctx.Logger.Errorf("ffmpeg stderr: %s", stderrOutput)
			return nil, fmt.Errorf("ffmpeg burn subtitles failed for %s: %w\nstderr: %s", file.Path, err, stderrOutput)
		}

		// 检查临时文件
		if _, err := os.Stat(tempFile); os.IsNotExist(err) {
			s.logs += fmt.Sprintf("临时文件未创建: %s\n", tempFile)
			return nil, fmt.Errorf("temp file was not created: %s", tempFile)
		}

		// 重命名临时文件
		if err := os.Rename(tempFile, outputPath); err != nil {
			os.Remove(tempFile)
			return nil, fmt.Errorf("failed to rename temp file: %w", err)
		}

		// 添加输出文件
		output = append(output, pipeline.FileInfo{
			Path:       outputPath,
			Type:       pipeline.FileTypeVideo,
			SourcePath: file.Path,
		})

		// 可选：删除 ASS 文件
		if s.deleteAss {
			if err := os.Remove(assPath); err != nil {
				logrus.WithError(err).WithField("file", assPath).Warn("failed to delete ASS file")
				s.logs += fmt.Sprintf("删除 ASS 文件失败: %s\n", assPath)
			} else {
				s.logs += fmt.Sprintf("已删除 ASS 文件: %s\n", assPath)
				ctx.Logger.Infof("已删除 ASS 文件: %s", assPath)
			}
		}

		// 可选：删除源视频文件
		if s.deleteSource && file.Path != outputPath {
			if err := os.Remove(file.Path); err != nil {
				logrus.WithError(err).WithField("file", file.Path).Warn("failed to delete source video file")
				s.logs += fmt.Sprintf("删除源视频文件失败: %s\n", file.Path)
			} else {
				s.logs += fmt.Sprintf("已删除源视频文件: %s\n", file.Path)
				ctx.Logger.Infof("已删除源视频文件: %s", file.Path)
			}
		}

		s.logs += fmt.Sprintf("字幕烧录完成: %s -> %s\n", filepath.Base(file.Path), filepath.Base(outputPath))
		ctx.Logger.Infof("字幕烧录完成: %s", outputPath)
	}

	return output, nil
}

// findAssFile 查找与视频文件同名的 .ass 字幕文件
func (s *BurnSubtitlesStage) findAssFile(videoPath string) string {
	rawExt := filepath.Ext(videoPath)
	base := strings.TrimSuffix(videoPath, rawExt)
	assPath := base + ".ass"
	if _, err := os.Stat(assPath); err == nil {
		return assPath
	}
	return ""
}

// escapeAssPath 转义 ASS 文件路径，用于 FFmpeg 的 ass 滤镜
// FFmpeg ass 滤镜语法: ass='path'
// 在单引号内，只需转义 \ 和 ' 两个字符
// Windows 路径: \ 替换为 /（跨平台兼容）
func escapeAssPath(path string) string {
	// 1. Windows 反斜杠 → 正斜杠
	escaped := strings.ReplaceAll(path, "\\", "/")
	// 2. 转义单引号（在单引号字符串内必须转义）
	escaped = strings.ReplaceAll(escaped, "'", "\\'")
	// 3. 用单引号包裹，保护所有特殊字符: ^ [] = ; , # ! 空格 Emoji 等
	return "'" + escaped + "'"
}

func (s *BurnSubtitlesStage) GetCommands() []string {
	return s.commands
}

func (s *BurnSubtitlesStage) GetLogs() string {
	return s.logs
}
