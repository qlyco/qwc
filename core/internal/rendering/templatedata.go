package rendering

import (
	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/pagination"
)

type TemplateData struct {
	URL       string
	Metadata  map[string]any
	Paginator *pagination.Paginator
	Group     *collections.Group
}
