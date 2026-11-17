package plugins

import (
	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/resources"
)

type CollectionsPlugin struct {
	store *collections.Store
}

func NewCollectionsPlugin(store *collections.Store) *CollectionsPlugin {
	return &CollectionsPlugin{store: store}
}

func (*CollectionsPlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*CollectionsPlugin) PluginName() string {
	return "collections"
}

func (plugin *CollectionsPlugin) List(pattern string, limit ...int) (collections.Source, error) {
	if len(limit) > 0 && limit[0] >= 0 {
		return plugin.store.Resolve(pattern, limit[0])
	}

	return plugin.store.Load(pattern)
}

func (plugin *CollectionsPlugin) Total(pattern string) (int, error) {
	return plugin.store.Total(pattern)
}
