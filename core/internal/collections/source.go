package collections

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/qlyco/qwc/core/internal/resources"
)

type SourceType string

const (
	SliceSource SourceType = resources.SliceSourceType

	MapSource SourceType = resources.MapSourceType
)

type Source interface {
	fmt.Stringer
	Type() SourceType
}

type Group struct {
	Name    string     `json:"name"`
	Key     string     `json:"-"`
	URL     string     `json:"url"`
	Date    string     `json:"date,omitempty"`
	Year    int        `json:"year,omitempty"`
	Month   int        `json:"month,omitempty"`
	Day     int        `json:"day,omitempty"`
	Count   int        `json:"count"`
	Entries Collection `json:"entries"`
}

type Groups map[string]Group

func (Collection) Type() SourceType {
	return SliceSource
}

func (Groups) Type() SourceType {
	return MapSource
}

func (groups Groups) Keys() []string {
	return slices.Sorted(maps.Keys(groups))
}

func (groups Groups) Limited(limit int) Groups {
	if limit <= 0 {
		return groups
	}

	limited := make(Groups, len(groups))

	for key, group := range groups {
		group.Entries = Cut(group.Entries, limit)
		limited[key] = group
	}

	return limited
}

func printJSON(value any) string {
	text, err := json.MarshalIndent(value, resources.BlankMarker, resources.JSONIndentMarker)

	if err != nil {
		return err.Error()
	}

	return string(text)
}

func (pages Collection) String() string {
	if pages == nil {
		pages = Collection{}
	}

	return printJSON([]*PageSummary(pages))
}

func (groups Groups) String() string {
	return printJSON(map[string]Group(groups))
}

func (group Group) String() string {
	return printJSON(group)
}
