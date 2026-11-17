package collections

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

func sortKeyOf(page *PageSummary) (string, bool) {
	value, found := page.Metadata[resources.SortKeyMetadata]

	if !found || value == nil {
		return "", false
	}

	var text string

	switch typed := value.(type) {
	case string:
		text = typed
	case float64:
		text = strconv.FormatFloat(typed, 'f', -1, 64)
	default:
		text = fmt.Sprint(typed)
	}

	return text, text != ""
}

func sortableDate(page *PageSummary) string {
	date, found := pageDate(page)

	if !found {
		text, _ := page.Metadata[resources.DateMetadata].(string)
		return text
	}

	return date.Format(resources.SortableDateLayout)
}

func sortPages(pages []*PageSummary) {
	slices.SortFunc(pages, func(left *PageSummary, right *PageSummary) int {
		leftKey, leftHasKey := sortKeyOf(left)
		rightKey, rightHasKey := sortKeyOf(right)

		if leftHasKey != rightHasKey {
			if leftHasKey {
				return -1
			}

			return 1
		}

		if leftHasKey {
			order := compareNatural(leftKey, rightKey)

			if order != 0 {
				return order
			}
		}

		leftDate := sortableDate(left)
		rightDate := sortableDate(right)

		if leftDate != rightDate {
			return strings.Compare(rightDate, leftDate)
		}

		return strings.Compare(left.URL, right.URL)
	})
}
