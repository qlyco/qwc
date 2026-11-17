package core

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/files"
	"github.com/qlyco/qwc/core/internal/pagination"
	"github.com/qlyco/qwc/core/internal/parsing"
	"github.com/qlyco/qwc/core/internal/rendering"
	"github.com/qlyco/qwc/core/internal/resources"
)

func (c *Composer) BuildSite() ([]string, error) {
	err := files.PrepareTemporaryOutput(c.rootDir)

	if err != nil {
		return nil, err
	}

	outputPaths, err := c.buildAll(resources.TemporaryOutputDir)

	if err != nil {
		discardErr := files.DiscardTemporaryOutput(c.rootDir)
		return nil, errors.Join(err, discardErr)
	}

	return outputPaths, files.PublishTemporaryOutput(c.rootDir)
}

func (c *Composer) buildAll(writeDir string) ([]string, error) {
	c.collectionStore.Reset()
	c.renderer.Reset()
	err := files.CopyStaticFiles(c.rootDir, writeDir)

	if err != nil {
		return nil, err
	}

	contentFiles, err := c.collectionStore.Files()

	if err != nil {
		return nil, err
	}

	writtenBy := map[string]string{}
	builtPaths := []string{}

	for _, pageData := range contentFiles {
		outPaths, err := c.buildFile(pageData, writeDir)

		if err != nil {
			return nil, err
		}

		for _, outPath := range outPaths {
			other, taken := writtenBy[outPath]

			if taken {
				return nil, fmt.Errorf(resources.ErrPageCollision, other, pageData.Path, files.PageURL(c.rootDir, outPath))
			}

			writtenBy[outPath] = pageData.Path
			builtPaths = append(builtPaths, outPath)
		}
	}

	return builtPaths, nil
}

func (c *Composer) BuildPage(path string) ([]string, error) {
	c.collectionStore.Reset()
	c.renderer.Reset()
	pageData, err := c.findContentFile(path)

	if err != nil {
		return nil, err
	}

	return c.buildFile(pageData, resources.OutputsDir)
}

func (c *Composer) findContentFile(path string) (*parsing.FileData, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(c.rootDir, path)
	}

	wantedPath, err := filepath.Abs(path)

	if err != nil {
		return nil, err
	}

	contentFiles, err := c.collectionStore.Files()

	if err != nil {
		return nil, err
	}

	for _, fileData := range contentFiles {
		filePath, err := filepath.Abs(fileData.Path)

		if err == nil && filePath == wantedPath {
			return fileData, nil
		}
	}

	return nil, fmt.Errorf(resources.ErrNotAContentFile, path)
}

func (c *Composer) buildFile(pageData *parsing.FileData, writeDir string) ([]string, error) {
	pages, err := c.buildPages(pageData, files.GetOutputPath(c.rootDir, pageData.Path))

	if err != nil {
		return nil, err
	}

	outputPaths := []string{}

	for _, page := range pages {
		err = c.renderPage(pageData, page, writeDir)

		if err != nil {
			return nil, err
		}

		outputPaths = append(outputPaths, page.OutputPath)
	}

	return outputPaths, nil
}

func (c *Composer) buildPages(pageData *parsing.FileData, firstOutputPath string) ([]pagination.Page, error) {
	paginate := pageData.FrontMatter.Paginate

	if paginate == nil {
		return []pagination.Page{{OutputPath: firstOutputPath, URL: pageData.URL}}, nil
	}

	pageSize := paginate.PageSizeOr(c.config.PageSize)
	source, err := c.collectionStore.Resolve(paginate.From, paginate.CollectionSizeOr(c.config.CollectionSize))

	if err != nil {
		return nil, err
	}

	switch resolved := source.(type) {
	case collections.Collection:
		return pagination.Build(c.rootDir, firstOutputPath, resolved, pageSize)
	case collections.Groups:
		return c.buildGroupPages(firstOutputPath, paginate.From, pageSize, resolved)
	default:
		return nil, fmt.Errorf(resources.ErrUnknownSource, paginate.From, source.Type())
	}
}

func (c *Composer) buildGroupPages(templateOutputPath string, variable string, pageSize int, groups collections.Groups) ([]pagination.Page, error) {
	_, err := c.collectionStore.TemplateOutputPath(variable)

	if err != nil {
		return nil, err
	}

	pages := []pagination.Page{}

	for _, key := range groups.Keys() {
		group := groups[key]
		groupOutputPath := collections.GroupOutputPath(templateOutputPath, group.Key)
		groupPages, err := pagination.Build(c.rootDir, groupOutputPath, group.Entries, pageSize)

		if err != nil {
			return nil, err
		}

		for _, page := range groupPages {
			page.Group = &group
			pages = append(pages, page)
		}
	}

	return pages, nil
}

func (c *Composer) usePlugin(id string) (any, error) {
	plugin, found := c.plugins[id]

	if !found {
		return nil, fmt.Errorf(resources.ErrPluginNotRegistered, id)
	}

	return plugin, nil
}

func (c *Composer) renderPage(pageData *parsing.FileData, page pagination.Page, writeDir string) error {
	data := &rendering.TemplateData{
		URL:       page.URL,
		Metadata:  pageData.Metadata,
		Paginator: page.Paginator,
		Group:     page.Group,
	}

	contents, err := c.renderer.Render(pageData, data)

	if err != nil {
		return err
	}

	return rendering.WriteFile(files.RedirectOutputPath(c.rootDir, page.OutputPath, writeDir), contents)
}
