package stages

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bililive-go/bililive-go/src/pipeline"
	"github.com/bililive-go/bililive-go/src/pkg/utils"
	"github.com/sirupsen/logrus"
)

// ConvertMp4Stage MP4 转换阶段
type ConvertMp4Stage struct {
	config       pipeline.StageConfig
	deleteSource bool
	commands     []string
	logs         string
}

// NewConvertMp4Stage 创建 MP4 转换阶段工厂
func NewConvertMp4Stage(config pipeline.StageConfig) (pipeline.Stage, error) {
	deleteSource := config.GetBoolOption(pipeline.OptionDeleteSource, false)
	return &ConvertMp4Stage{
		config:       config,
		deleteSource: deleteSource,
	}, nil
}

func (s *ConvertMp4Stage) Name() string {
	return pipeline.StageNameConvertMp4
}

func (s *ConvertMp4Stage) Execute(ctx *pipeline.PipelineContext, input []pipeline.FileInfo) ([]pipeline.FileInfo, error) {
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

		// 如果已经是 MP4 文件，跳过
		rawExt := filepath.Ext(file.Path)
		if strings.EqualFold(rawExt, ".mp4") {
			s.logs += fmt.Sprintf("文件 %s 已经是 MP4 格式，跳过转换。\n", filepath.Base(file.Path))
			output = append(output, file)
			continue
		}

		// 确定输出文件名（使用原始大小写后缀裁剪，避免 .FLV/.MKV 裁剪失败）
		base := strings.TrimSuffix(file.Path, rawExt)
		outputPath := base + ".mp4"

		// 临时文件路径
		dir := filepath.Dir(outputPath)
		baseName := filepath.Base(outputPath)
		tempFile := filepath.Join(dir, ".converting_"+baseName)

		ctx.Logger.Infof("转换 MP4: %s -> %s", file.Path, outputPath)

		// 构建 ffmpeg 命令
		args := []string{
			"-i", file.Path,
			"-c", "copy",
			"-movflags", "+faststart",
			"-y",
			tempFile,
		}

		cmdStr := fmt.Sprintf("%s %s", ffmpegPath, strings.Join(args, " "))
		s.commands = append(s.commands, cmdStr)

		cmd := exec.CommandContext(ctx.Ctx, ffmpegPath, args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			os.Remove(tempFile)
			s.logs += fmt.Sprintf("ffmpeg 转换失败: %s - %s\n%s\n", file.Path, err.Error(), string(out))
			return nil, fmt.Errorf("ffmpeg conversion failed for %s: %w", file.Path, err)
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

		// 删除原始文件
		if s.deleteSource && file.Path != outputPath {
			if err := os.Remove(file.Path); err != nil {
				logrus.WithError(err).WithField("file", file.Path).Warn("failed to delete original file")
				s.logs += fmt.Sprintf("删除原始文件失败: %s\n", file.Path)
			} else {
				s.logs += fmt.Sprintf("已删除原始文件: %s\n", file.Path)
				ctx.Logger.Infof("已删除原始文件: %s", file.Path)
			}
		} else {
			// 保留原始文件在输出中
			if !s.deleteSource {
				output = append(output, file)
			}
		}

		s.logs += fmt.Sprintf("转换完成: %s -> %s\n", filepath.Base(file.Path), filepath.Base(outputPath))
		ctx.Logger.Infof("MP4 转换完成: %s", outputPath)
	}

	return output, nil
}

func (s *ConvertMp4Stage) GetCommands() []string {
	return s.commands
}

func (s *ConvertMp4Stage) GetLogs() string {
	return s.logs
}
