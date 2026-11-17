package plugins

import (
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type StringsPlugin struct{}

func (*StringsPlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*StringsPlugin) PluginName() string {
	return "strings"
}

func (*StringsPlugin) ToUpperCase(source string) string {
	return strings.ToUpper(source)
}

func (*StringsPlugin) ToLowerCase(source string) string {
	return strings.ToLower(source)
}

func (*StringsPlugin) ToTitleCase(source string, lang ...string) string {
	langStr := resources.DefaultLanguageTag

	if len(lang) > 0 && lang[0] != "" {
		langStr = lang[0]
	}

	langTag, err := language.Parse(langStr)

	if err != nil {
		langTag = language.English
	}

	caser := cases.Title(langTag)
	return caser.String(source)
}

func (*StringsPlugin) Replace(source string, target string, replacement string, amount int) string {
	return strings.Replace(source, target, replacement, amount)
}

func (*StringsPlugin) ReplaceAll(source string, target string, replacement string) string {
	return strings.ReplaceAll(source, target, replacement)
}
