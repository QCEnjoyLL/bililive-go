package utils

import (
	"text/template"

	"github.com/Masterminds/sprig"
	"github.com/bililive-go/bililive-go/src/configs"
)

func getFunctionList(config *configs.Config) map[string]any {
	filenameFilters := []StringFilter{
		UnescapeHTMLEntity,
		ReplaceIllegalChar,
	}
	if config.Feature.RemoveSymbolOtherCharacter {
		filenameFilters = append(filenameFilters, RemoveSymbolOtherChar)
	}
	return map[string]any{
		"decodeUnicode":      ParseUnicode,
		"replaceIllegalChar": ReplaceIllegalChar,
		"unescapeHTMLEntity": UnescapeHTMLEntity,
		"filenameFilter":     NewStringFilterChain(filenameFilters...).Do,
	}
}

func GetFuncMap(config *configs.Config) template.FuncMap {
	funcs := sprig.TxtFuncMap()
	// 禁止在文件名模板中读取进程环境变量，防止通过预览或配置泄露密钥
	delete(funcs, "env")
	delete(funcs, "expandenv")
	for key, fn := range getFunctionList(config) {
		funcs[key] = fn
	}
	return funcs
}
