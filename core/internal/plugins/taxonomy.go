package plugins

import (
	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/resources"
)

type TaxonomyPlugin struct {
	store *collections.Store
}

func NewTaxonomyPlugin(store *collections.Store) *TaxonomyPlugin {
	return &TaxonomyPlugin{store: store}
}

func (*TaxonomyPlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*TaxonomyPlugin) PluginName() string {
	return "taxonomy"
}

func (plugin *TaxonomyPlugin) TermURL(name string) (string, error) {
	tags, err := plugin.store.All(resources.TagListVariable)

	if err != nil {
		return "", err
	}

	return findGroupURL(tags, collections.TagKey(name)), nil
}

func findGroupURL(items collections.Collection, groupSlug string) string {
	for _, item := range items {
		itemSlug, _ := item.Metadata[resources.GroupSlugKey].(string)

		if itemSlug == groupSlug {
			return item.URL
		}
	}

	return ""
}
