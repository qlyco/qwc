package plugins

import (
	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/resources"
)

type ArchivePlugin struct {
	store *collections.Store
}

func NewArchivePlugin(store *collections.Store) *ArchivePlugin {
	return &ArchivePlugin{store: store}
}

func (*ArchivePlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*ArchivePlugin) PluginName() string {
	return "archive"
}

func (plugin *ArchivePlugin) YearURL(dateText string) (string, error) {
	return plugin.dateURL(dateText, resources.YearListVariable, 1)
}

func (plugin *ArchivePlugin) MonthURL(dateText string) (string, error) {
	return plugin.dateURL(dateText, resources.MonthListVariable, 2)
}

func (plugin *ArchivePlugin) DayURL(dateText string) (string, error) {
	return plugin.dateURL(dateText, resources.DayListVariable, 3)
}

func (plugin *ArchivePlugin) dateURL(dateText string, variable string, parts int) (string, error) {
	date, valid := collections.ParseDate(dateText)

	if !valid {
		return "", nil
	}

	groups, err := plugin.store.All(variable)

	if err != nil {
		return "", err
	}

	return findGroupURL(groups, collections.DateKey(date, parts)), nil
}
