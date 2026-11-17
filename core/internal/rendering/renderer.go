package rendering

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/qlyco/qwc/core/internal/files"
	"github.com/qlyco/qwc/core/internal/parsing"
	"github.com/qlyco/qwc/core/internal/resources"
	qwctemplate "github.com/qlyco/qwc/core/internal/template"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	goldmarkhtml "github.com/yuin/goldmark/renderer/html"
)

type Renderer struct {
	rootDir            string
	funcs              map[string]any
	markdownDefaults   parsing.MarkdownSettings
	markdownConverters map[parsing.MarkdownSettings]goldmark.Markdown
	includes           []templateFile
	layouts            map[string]layoutFile
	chainTemplates     map[string]*templateSets
}

type templateFile struct {
	name string
	text string
}

type layoutFile struct {
	templateFile
	parent string
}

type templateSets struct {
	html qwctemplate.TemplateEngine
	text qwctemplate.TemplateEngine
}

func NewRenderer(rootDir string, funcs map[string]any, markdownDefaults parsing.MarkdownSettings) *Renderer {
	return &Renderer{
		rootDir:            rootDir,
		funcs:              funcs,
		markdownDefaults:   markdownDefaults,
		markdownConverters: map[parsing.MarkdownSettings]goldmark.Markdown{},
	}
}

func (renderer *Renderer) Reset() {
	renderer.includes = nil
	renderer.layouts = nil
	renderer.chainTemplates = nil
}

func (renderer *Renderer) Render(pageData *parsing.FileData, data *TemplateData) (string, error) {
	err := renderer.load()

	if err != nil {
		return "", err
	}

	layouts, err := renderer.layoutChain(pageData.FrontMatter.Layout)

	if err != nil {
		return "", err
	}

	sets, err := renderer.templatesFor(layouts)

	if err != nil {
		return "", err
	}

	extension := filepath.Ext(pageData.Path)
	pageTemplates := sets.text
	layoutTemplates := sets.text

	if extension == resources.HTMLExtension {
		pageTemplates = sets.html
	}

	if extension == resources.HTMLExtension || extension == resources.MarkdownExtension {
		layoutTemplates = sets.html
	}

	contents := string(pageData.Contents)

	if !pageData.FrontMatter.SkipTemplates {
		contents, err = renderer.execute(pageTemplates, renderer.templateName(pageData.Path), contents, data)

		if err != nil {
			return "", err
		}
	}

	if extension == resources.MarkdownExtension {
		settings := renderer.markdownDefaults.With(pageData.FrontMatter.Markdown)
		contents, err = renderer.toHTML(contents, settings)

		if err != nil {
			return "", err
		}
	}

	for _, layout := range layouts {
		contents, err = renderer.wrap(layoutTemplates, layout, contents, data)

		if err != nil {
			return "", err
		}
	}

	return contents, nil
}

func (renderer *Renderer) execute(templates qwctemplate.TemplateEngine, name string, contents string, data *TemplateData) (string, error) {
	pageTemplates, err := templates.Clone(nil)

	if err != nil {
		return "", err
	}

	err = pageTemplates.Parse(name, contents)

	if err != nil {
		return "", err
	}

	var output bytes.Buffer
	err = pageTemplates.Execute(&output, name, data)
	return output.String(), err
}

func (renderer *Renderer) wrap(templates qwctemplate.TemplateEngine, layout string, contents string, data *TemplateData) (string, error) {
	layoutTemplates, err := templates.Clone(map[string]any{
		resources.ContentFunctionName: func() template.HTML {
			return template.HTML(contents)
		},
	})

	if err != nil {
		return "", err
	}

	var output bytes.Buffer
	err = layoutTemplates.Execute(&output, renderer.templateName(renderer.layoutPath(layout)), data)
	return output.String(), err
}

func (renderer *Renderer) layoutChain(layout string) ([]string, error) {
	chain := []string{}

	for layout != "" {
		layout = path.Clean(layout)
		file, found := renderer.layouts[layout]

		if !found {
			return nil, fmt.Errorf(resources.ErrLayoutNotFound, layout)
		}

		if slices.Contains(chain, layout) {
			return nil, fmt.Errorf(resources.ErrLayoutCycle, layout)
		}

		chain = append(chain, layout)
		layout = file.parent
	}

	return chain, nil
}

func (renderer *Renderer) templatesFor(chain []string) (*templateSets, error) {
	key := ""

	if len(chain) > 0 {
		key = chain[0]
	}

	cached, found := renderer.chainTemplates[key]

	if found {
		return cached, nil
	}

	funcs := renderer.templateFuncs()
	templateFiles := []templateFile{{name: resources.ContentTemplateName, text: resources.ContentTemplateText}}
	templateFiles = append(templateFiles, renderer.includes...)

	for index := len(chain) - 1; index >= 0; index-- {
		templateFiles = append(templateFiles, renderer.layouts[chain[index]].templateFile)
	}

	sets := &templateSets{html: qwctemplate.NewHTML(funcs), text: qwctemplate.NewText(funcs)}

	for _, file := range templateFiles {
		err := sets.html.Parse(file.name, file.text)

		if err != nil {
			return nil, err
		}

		err = sets.text.Parse(file.name, file.text)

		if err != nil {
			return nil, err
		}
	}

	renderer.chainTemplates[key] = sets
	return sets, nil
}

func (renderer *Renderer) load() error {
	if renderer.layouts != nil {
		return nil
	}

	includePaths, err := files.ListFiles(filepath.Join(renderer.rootDir, resources.IncludesDir), resources.HTMLExtension)

	if err != nil {
		return err
	}

	includes := []templateFile{}

	for _, includePath := range includePaths {
		contents, err := os.ReadFile(includePath)

		if err != nil {
			return err
		}

		includes = append(includes, templateFile{name: renderer.templateName(includePath), text: string(contents)})
	}

	layoutsDir := filepath.Join(renderer.rootDir, resources.LayoutsDir)
	layoutPaths, err := files.ListFiles(layoutsDir)

	if err != nil {
		return err
	}

	layouts := map[string]layoutFile{}
	checkTemplates := qwctemplate.NewText(renderer.templateFuncs())

	for _, layoutPath := range layoutPaths {
		fileData, err := parsing.Parse(layoutPath)

		if err != nil {
			return err
		}

		file := templateFile{name: renderer.templateName(layoutPath), text: string(fileData.Contents)}
		err = checkTemplates.Parse(file.name, file.text)

		if err != nil {
			return err
		}

		relativePath, _ := filepath.Rel(layoutsDir, layoutPath)
		layouts[filepath.ToSlash(relativePath)] = layoutFile{templateFile: file, parent: fileData.FrontMatter.Layout}
	}

	renderer.includes = includes
	renderer.layouts = layouts
	renderer.chainTemplates = map[string]*templateSets{}
	return nil
}

func (renderer *Renderer) templateFuncs() map[string]any {
	funcs := map[string]any{resources.ContentFunctionName: func() template.HTML {
		return ""
	}}

	for name, function := range renderer.funcs {
		funcs[name] = function
	}

	return funcs
}

func (renderer *Renderer) layoutPath(layout string) string {
	return filepath.Join(renderer.rootDir, resources.LayoutsDir, filepath.FromSlash(layout))
}

func (renderer *Renderer) templateName(filePath string) string {
	relativePath, err := filepath.Rel(renderer.rootDir, filePath)

	if err != nil {
		return filepath.ToSlash(filePath)
	}

	return filepath.ToSlash(relativePath)
}

func (renderer *Renderer) toHTML(contents string, settings parsing.MarkdownSettings) (string, error) {
	var output bytes.Buffer
	err := renderer.markdownConverter(settings).Convert([]byte(contents), &output)
	return output.String(), err
}

func (renderer *Renderer) markdownConverter(settings parsing.MarkdownSettings) goldmark.Markdown {
	converter, found := renderer.markdownConverters[settings]

	if found {
		return converter
	}

	extensions := []goldmark.Extender{extension.GFM, extension.Footnote, extension.DefinitionList}
	parserOptions := []parser.Option{parser.WithAttribute()}

	if settings.HeadingIDs {
		parserOptions = append(parserOptions, parser.WithAutoHeadingID())
	}

	if settings.SmartTypography {
		extensions = append(extensions, extension.Typographer)
	}

	converter = goldmark.New(
		goldmark.WithExtensions(extensions...),
		goldmark.WithParserOptions(parserOptions...),
		goldmark.WithRendererOptions(goldmarkhtml.WithUnsafe()),
	)

	renderer.markdownConverters[settings] = converter
	return converter
}
