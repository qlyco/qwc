package parsing

import (
	"errors"
	"fmt"
	"html/template"

	"github.com/qlyco/qwc/core/internal/resources"
)

type FileData struct {
	Path        string
	URL         string
	Metadata    map[string]any
	FrontMatter FrontMatter
	Contents    template.HTML
}

type FrontMatter struct {
	Layout        string
	Draft         bool
	SkipTemplates bool
	Paginate      *Paginate
	Markdown      map[string]bool
}

type MarkdownSettings struct {
	HeadingIDs      bool `json:"heading_ids"`
	SmartTypography bool `json:"smart_typography"`
}

func (settings MarkdownSettings) With(changes map[string]bool) MarkdownSettings {
	for key, enabled := range changes {
		switch key {
		case resources.MarkdownHeadingIDsKey:
			settings.HeadingIDs = enabled
		case resources.MarkdownSmartTypographyKey:
			settings.SmartTypography = enabled
		}
	}

	return settings
}

type Paginate struct {
	From           string
	PageSize       float64
	CollectionSize float64
}

func readFrontMatter(metadata map[string]any) (FrontMatter, error) {
	layout, _ := metadata[resources.LayoutMetadata].(string)
	draft, _ := metadata[resources.DraftMetadata].(bool)
	skipTemplates, _ := metadata[resources.SkipTemplatesMetadata].(bool)
	markdown, err := readMarkdownSettings(metadata)

	if err != nil {
		return FrontMatter{}, err
	}

	frontMatter := FrontMatter{Layout: layout, Draft: draft, SkipTemplates: skipTemplates, Markdown: markdown}

	settings, _ := metadata[resources.PaginationMetadata].(map[string]any)
	source, _ := settings[resources.PaginationSourceKey].(string)

	if source == "" {
		return frontMatter, nil
	}

	pageSize, _ := settings[resources.PaginationPageSizeKey].(float64)
	collectionSize, hasCollectionSize := settings[resources.PaginationCollectionSizeKey].(float64)

	if !hasCollectionSize {
		collectionSize = -1
	}

	frontMatter.Paginate = &Paginate{From: source, PageSize: pageSize, CollectionSize: collectionSize}
	return frontMatter, nil
}

func readMarkdownSettings(metadata map[string]any) (map[string]bool, error) {
	value, found := metadata[resources.MarkdownMetadata]

	if !found {
		return nil, nil
	}

	settings, isObject := value.(map[string]any)

	if !isObject {
		return nil, errors.New(resources.ErrMarkdownSettingValueInvalid)
	}

	changes := map[string]bool{}

	for key, setting := range settings {
		enabled, isBool := setting.(bool)
		isKnownKey := key == resources.MarkdownHeadingIDsKey || key == resources.MarkdownSmartTypographyKey

		if !isKnownKey || !isBool {
			return nil, fmt.Errorf(resources.ErrInvalidMarkdownSetting, key)
		}

		changes[key] = enabled
	}

	return changes, nil
}

func (frontMatter FrontMatter) Source() string {
	if frontMatter.Paginate == nil {
		return ""
	}

	return frontMatter.Paginate.From
}

func (paginate *Paginate) PageSizeOr(fallback int) int {
	if paginate.PageSize < 1 {
		return fallback
	}

	return int(paginate.PageSize)
}

func (paginate *Paginate) CollectionSizeOr(fallback int) int {
	if paginate.CollectionSize < 0 {
		return fallback
	}

	return int(paginate.CollectionSize)
}
