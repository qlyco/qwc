package core

import (
	"net/url"

	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/plugins"
)

func standardPlugins(rootDir string, address *url.URL, store *collections.Store) map[string]Plugin {
	pluginList := []Plugin{
		&plugins.StringsPlugin{},
		plugins.NewURLPlugin(address),
		plugins.NewDataPlugin(rootDir),
		plugins.NewCollectionsPlugin(store),
		plugins.NewTaxonomyPlugin(store),
		plugins.NewArchivePlugin(store),
		plugins.NewImagePlugin(rootDir),
	}

	list := map[string]Plugin{}

	for _, plugin := range pluginList {
		list[pluginID(plugin)] = plugin
	}

	return list
}
