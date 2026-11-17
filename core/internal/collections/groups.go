package collections

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/qlyco/qwc/core/internal/files"
	"github.com/qlyco/qwc/core/internal/resources"
)

type groupType struct {
	listVariable    string
	entriesVariable string
	dateParts       int
}

var groupTypes = []groupType{
	{listVariable: resources.TagListVariable, entriesVariable: resources.TagEntriesVariable, dateParts: 0},
	{listVariable: resources.YearListVariable, entriesVariable: resources.YearEntriesVariable, dateParts: 1},
	{listVariable: resources.MonthListVariable, entriesVariable: resources.MonthEntriesVariable, dateParts: 2},
	{listVariable: resources.DayListVariable, entriesVariable: resources.DayEntriesVariable, dateParts: 3},
}

type nestedType struct {
	variable         string
	keyWord          string
	parentVariable   string
	childrenVariable string
}

var nestedTypes = []nestedType{
	{variable: resources.MonthsByYearVariable, keyWord: resources.MonthsKeyWord, parentVariable: resources.YearEntriesVariable, childrenVariable: resources.MonthListVariable},
	{variable: resources.DaysByMonthVariable, keyWord: resources.DaysKeyWord, parentVariable: resources.MonthEntriesVariable, childrenVariable: resources.DayListVariable},
}

func IsGroupSource(variable string) bool {
	for _, chosen := range groupTypes {
		if chosen.entriesVariable == variable {
			return true
		}
	}

	for _, nested := range nestedTypes {
		if nested.variable == variable {
			return true
		}
	}

	return false
}

func (store *Store) groups(variable string) (Groups, error) {
	cached, found := store.groupCache[variable]

	if found {
		return cached, nil
	}

	var groups Groups
	var err error

	for _, nested := range nestedTypes {
		if nested.variable == variable {
			groups, err = store.buildNestedGroups(nested)
		}
	}

	for _, chosen := range groupTypes {
		if chosen.entriesVariable == variable {
			groups, err = store.buildGroups(chosen)
		}
	}

	if err != nil {
		return nil, err
	}

	store.groupCache[variable] = groups
	return groups, nil
}

func (store *Store) buildGroups(chosen groupType) (Groups, error) {
	pages, err := store.All(resources.RecursiveMarker)

	if err != nil {
		return nil, err
	}

	templateOutputPath, err := store.TemplateOutputPath(chosen.entriesVariable)

	if err != nil {
		return nil, err
	}

	groups := Groups{}

	for _, page := range pages {
		pageGroups, err := groupsOfPage(page, chosen.dateParts)

		if err != nil {
			return nil, err
		}

		for _, emptyGroup := range pageGroups {
			group, found := groups[emptyGroup.Key]

			if !found {
				group = emptyGroup
				group.URL = store.groupURL(templateOutputPath, group.Key)
			}

			group.Entries = append(group.Entries, page)
			group.Count = len(group.Entries)
			date, hasDate := pageDate(page)

			if hasDate && date.Format(resources.SortableDateLayout) > group.Date {
				group.Date = date.Format(resources.SortableDateLayout)
			}

			groups[group.Key] = group
		}
	}

	return groups, nil
}

func (store *Store) buildNestedGroups(nested nestedType) (Groups, error) {
	parents, err := store.groups(nested.parentVariable)

	if err != nil {
		return nil, err
	}

	children, err := store.All(nested.childrenVariable)

	if err != nil {
		return nil, err
	}

	templateOutputPath, err := store.TemplateOutputPath(nested.variable)

	if err != nil {
		return nil, err
	}

	groups := Groups{}

	for _, parent := range parents {
		group := parent
		group.Key = path.Join(parent.Key, nested.keyWord)
		group.URL = store.groupURL(templateOutputPath, group.Key)
		group.Entries = Collection{}

		for _, child := range children {
			childKey, _ := child.Metadata[resources.GroupSlugKey].(string)

			if path.Dir(childKey) == parent.Key {
				group.Entries = append(group.Entries, child)
			}
		}

		group.Count = len(group.Entries)
		groups[group.Key] = group
	}

	return groups, nil
}

func (store *Store) listItems(chosen groupType) (Collection, error) {
	groups, err := store.groups(chosen.entriesVariable)

	if err != nil {
		return nil, err
	}

	items := Collection{}

	for _, group := range groups {
		metadata := map[string]any{
			resources.GroupNameKey:  group.Name,
			resources.GroupSlugKey:  group.Key,
			resources.GroupCountKey: group.Count,
			resources.DateMetadata:  group.Date,
		}

		if chosen.dateParts == 0 {
			metadata[resources.SortKeyMetadata] = group.Key
		}

		if group.Year > 0 {
			metadata[resources.GroupYearKey] = group.Year
		}

		if group.Month > 0 {
			metadata[resources.GroupMonthKey] = group.Month
		}

		if group.Day > 0 {
			metadata[resources.GroupDayKey] = group.Day
		}

		items = append(items, &PageSummary{URL: group.URL, Metadata: metadata})
	}

	return items, nil
}

func groupsOfPage(page *PageSummary, dateParts int) ([]Group, error) {
	if dateParts == 0 {
		return tagGroups(page)
	}

	date, found := pageDate(page)

	if !found {
		return nil, nil
	}

	return []Group{dateGroup(date, dateParts)}, nil
}

func tagGroups(page *PageSummary) ([]Group, error) {
	names := []string{}

	switch tags := page.Metadata[resources.TagsMetadata].(type) {
	case string:
		names = append(names, tags)
	case []any:
		for _, tag := range tags {
			name, isText := tag.(string)

			if isText {
				names = append(names, name)
			}
		}
	}

	groups := []Group{}
	seen := map[string]bool{}

	for _, name := range names {
		key := TagKey(name)

		if !isValidTag(key) {
			return nil, fmt.Errorf(resources.ErrInvalidTag, name, page.URL)
		}

		if seen[key] {
			continue
		}

		seen[key] = true
		groups = append(groups, Group{Key: key, Name: strings.TrimSpace(name)})
	}

	return groups, nil
}

func TagKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func isValidTag(key string) bool {
	if key == "" {
		return false
	}

	for index, character := range key {
		isLetterOrDigit := unicode.IsLetter(character) || unicode.IsDigit(character)

		if index == 0 && !isLetterOrDigit && !strings.ContainsRune(resources.TagStartSymbols, character) {
			return false
		}

		if !isLetterOrDigit && !strings.ContainsRune(resources.TagSymbols, character) {
			return false
		}
	}

	return true
}

func dateGroup(date time.Time, parts int) Group {
	year := date.Year()
	month := int(date.Month())
	day := date.Day()

	switch parts {
	case 1:
		return Group{
			Key:  fmt.Sprintf(resources.YearKeyFormat, year),
			Name: fmt.Sprintf(resources.YearNameFormat, year),
			Year: year,
		}
	case 2:
		return Group{
			Key:   fmt.Sprintf(resources.MonthKeyFormat, year, month),
			Name:  fmt.Sprintf(resources.MonthNameFormat, year, month),
			Year:  year,
			Month: month,
		}
	default:
		return Group{
			Key:   fmt.Sprintf(resources.DayKeyFormat, year, month, day),
			Name:  fmt.Sprintf(resources.DayNameFormat, year, month, day),
			Year:  year,
			Month: month,
			Day:   day,
		}
	}
}

func DateKey(date time.Time, parts int) string {
	return dateGroup(date, parts).Key
}

func pageDate(page *PageSummary) (time.Time, bool) {
	text, _ := page.Metadata[resources.DateMetadata].(string)
	return ParseDate(text)
}

func ParseDate(text string) (time.Time, bool) {
	for _, layout := range resources.DateLayouts {
		date, err := time.Parse(layout, strings.TrimSpace(text))

		if err == nil {
			return date, true
		}
	}

	return time.Time{}, false
}

func (store *Store) TemplateOutputPath(variable string) (string, error) {
	err := store.findTemplates()

	if err != nil {
		return "", err
	}

	sourcePath, found := store.templates[variable]

	if !found {
		return "", nil
	}

	return files.GetOutputPath(store.rootDir, sourcePath), nil
}

func (store *Store) findTemplates() error {
	if store.templates != nil {
		return nil
	}

	contentFiles, err := store.Files()

	if err != nil {
		return err
	}

	templates := map[string]string{}

	for _, fileData := range contentFiles {
		if !IsTemplate(fileData) {
			continue
		}

		variable := fileData.FrontMatter.Source()
		other, taken := templates[variable]

		if taken {
			return fmt.Errorf(resources.ErrMultipleEntriesPages, store.shortPath(other), store.shortPath(fileData.Path), variable)
		}

		templates[variable] = fileData.Path
	}

	store.templates = templates
	return nil
}

func (store *Store) groupURL(templateOutputPath string, key string) string {
	if templateOutputPath == "" {
		return ""
	}

	return files.PageURL(store.rootDir, GroupOutputPath(templateOutputPath, key))
}

func GroupOutputPath(templateOutputPath string, key string) string {
	name := filepath.Base(templateOutputPath)

	if filepath.Ext(name) == resources.HTMLExtension {
		name = resources.IndexFileName
	}

	return filepath.Join(filepath.Dir(templateOutputPath), filepath.FromSlash(key), name)
}

func (store *Store) shortPath(path string) string {
	relativePath, err := filepath.Rel(store.rootDir, path)

	if err != nil {
		return path
	}

	return relativePath
}
