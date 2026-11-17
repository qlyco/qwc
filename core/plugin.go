package core

import (
	"fmt"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

type Plugin interface {
	PluginAuthor() string
	PluginName() string
}

func pluginID(plugin Plugin) string {
	return strings.ToLower(fmt.Sprintf(resources.PluginIDFormat, plugin.PluginAuthor(), plugin.PluginName()))
}
