package collections

import (
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/qlyco/qwc/core/internal/files"
	"github.com/qlyco/qwc/core/internal/parsing"
	"github.com/qlyco/qwc/core/internal/resources"
)

type PageSummary struct {
	URL      string         `json:"url"`
	Metadata map[string]any `json:"metadata"`
	Contents template.HTML  `json:"-"`
}

type Store struct {
	rootDir   string
	limit     int
	files     []*parsing.FileData
	templates map[string]string

	listCache  map[string]Collection
	groupCache map[string]Groups
}

func NewStore(rootDir string, limit int) *Store {
	store := &Store{rootDir: rootDir, limit: limit}
	store.Reset()
	return store
}

func (store *Store) Reset() {
	store.files = nil
	store.templates = nil
	store.listCache = map[string]Collection{}
	store.groupCache = map[string]Groups{}
}

func (store *Store) Files() ([]*parsing.FileData, error) {
	if store.files != nil {
		return store.files, nil
	}

	paths, err := files.ListFiles(filepath.Join(store.rootDir, resources.ContentDir))

	if err != nil {
		return nil, err
	}

	contentFiles := []*parsing.FileData{}

	for _, filePath := range paths {
		fileData, err := parsing.Parse(filePath)

		if err != nil {
			return nil, err
		}

		fileData.URL = files.PageURL(store.rootDir, files.GetOutputPath(store.rootDir, filePath))
		contentFiles = append(contentFiles, fileData)
	}

	store.files = contentFiles
	return contentFiles, nil
}

func IsTemplate(fileData *parsing.FileData) bool {
	return IsGroupSource(fileData.FrontMatter.Source())
}

func (store *Store) All(name string) (Collection, error) {
	if IsGroupSource(name) {
		return nil, fmt.Errorf(resources.ErrNotAList, name)
	}

	cached, found := store.listCache[name]

	if found {
		return cached, nil
	}

	pages, err := store.buildList(name)

	if err != nil {
		return nil, err
	}

	sortPages(pages)
	store.listCache[name] = pages
	return pages, nil
}

func (store *Store) buildList(name string) (Collection, error) {
	for _, chosen := range groupTypes {
		if chosen.listVariable == name {
			return store.listItems(chosen)
		}
	}

	pattern, err := parseCollectionPattern(name)

	if err != nil {
		return nil, err
	}

	return store.match(pattern)
}

func (store *Store) match(pattern *collectionPattern) (Collection, error) {
	if pattern.static && pattern.foldersOnly {
		return Collection{}, nil
	}

	baseDir := filepath.Join(store.rootDir, resources.ContentDir)

	if pattern.static {
		baseDir = filepath.Join(store.rootDir, resources.StaticDir)
	}

	_, err := os.Stat(filepath.Join(baseDir, filepath.FromSlash(pattern.root)))

	if errors.Is(err, fs.ErrNotExist) && pattern.root == "" {
		return Collection{}, nil
	}

	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf(resources.ErrCollectionFolderMissing, pattern.key, pattern.root)
	}

	if err != nil {
		return nil, err
	}

	var pages Collection

	switch {
	case pattern.static:
		pages, err = store.staticPages(baseDir, pattern)
	case pattern.foldersOnly:
		pages, err = store.folderPages(pattern)
	default:
		pages, err = store.filePages(pattern)
	}

	if err != nil {
		return nil, err
	}

	return pages, nil
}

func (store *Store) filePages(pattern *collectionPattern) (Collection, error) {
	contentFiles, err := store.Files()

	if err != nil {
		return nil, err
	}

	pages := Collection{}

	for _, fileData := range contentFiles {
		if isListingPage(fileData.Path) || !pattern.matcher.MatchString(store.relative(fileData.Path)) {
			continue
		}

		if pattern.pagesOnly && !isPage(fileData.Path) {
			continue
		}

		if fileData.FrontMatter.Draft || IsTemplate(fileData) {
			continue
		}

		pages = append(pages, summaryOf(fileData))
	}

	return pages, nil
}

func (store *Store) folderPages(pattern *collectionPattern) (Collection, error) {
	contentFiles, err := store.Files()

	if err != nil {
		return nil, err
	}

	chosen := map[string]*parsing.FileData{}

	for _, fileData := range contentFiles {
		folder := path.Dir(store.relative(fileData.Path))

		if folder == resources.CurrentDirMarker {
			folder = ""
		}

		if !isListingPage(fileData.Path) || folder == pattern.root || !pattern.matcher.MatchString(folder) {
			continue
		}

		_, known := chosen[folder]

		if !known || filepath.Ext(fileData.Path) == resources.MarkdownExtension {
			chosen[folder] = fileData
		}
	}

	pages := Collection{}

	for _, fileData := range chosen {
		if !fileData.FrontMatter.Draft && !IsTemplate(fileData) {
			pages = append(pages, summaryOf(fileData))
		}
	}

	return pages, nil
}

func (store *Store) staticPages(staticDir string, pattern *collectionPattern) (Collection, error) {
	pages := Collection{}
	paths, err := files.ListFiles(staticDir)

	if err != nil {
		return nil, err
	}

	for _, filePath := range paths {
		relativePath, _ := filepath.Rel(staticDir, filePath)

		if pattern.matcher.MatchString(filepath.ToSlash(relativePath)) {
			outputPath := filepath.Join(store.rootDir, resources.OutputsDir, relativePath)
			pages = append(pages, &PageSummary{URL: files.PageURL(store.rootDir, outputPath), Metadata: map[string]any{}})
		}
	}

	return pages, nil
}

func (store *Store) relative(filePath string) string {
	relativePath, _ := filepath.Rel(filepath.Join(store.rootDir, resources.ContentDir), filePath)
	return filepath.ToSlash(relativePath)
}

func summaryOf(fileData *parsing.FileData) *PageSummary {
	return &PageSummary{URL: fileData.URL, Metadata: fileData.Metadata, Contents: fileData.Contents}
}

func (store *Store) Load(name string) (Source, error) {
	return store.Resolve(name, store.limit)
}

func (store *Store) Resolve(name string, limit int) (Source, error) {
	if IsGroupSource(name) {
		groups, err := store.groups(name)

		if err != nil {
			return nil, err
		}

		return groups.Limited(limit), nil
	}

	pages, err := store.All(name)

	if err != nil {
		return nil, err
	}

	return Cut(pages, limit), nil
}

func Cut(pages Collection, limit int) Collection {
	if limit > 0 && len(pages) > limit {
		return pages[:limit]
	}

	return pages
}

func (store *Store) Total(name string) (int, error) {
	source, err := store.Resolve(name, 0)

	if err != nil {
		return 0, err
	}

	switch resolved := source.(type) {
	case Collection:
		return len(resolved), nil
	case Groups:
		return len(resolved), nil
	}

	return 0, nil
}

func isListingPage(filePath string) bool {
	return isPage(filePath) && strings.TrimSuffix(filepath.Base(filePath), filepath.Ext(filePath)) == resources.IndexBaseName
}

func isPage(filePath string) bool {
	extension := filepath.Ext(filePath)
	return extension == resources.MarkdownExtension || extension == resources.HTMLExtension
}
