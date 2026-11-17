package template

import (
	"io"
	"text/template"

	"github.com/qlyco/qwc/core/internal/resources"
)

type textTemplate struct {
	templates *template.Template
}

func NewText(funcs map[string]any) TemplateEngine {
	templates := template.New(resources.SetTemplateName)
	templates.Funcs(funcs)
	return &textTemplate{templates: templates}
}

func (t *textTemplate) Parse(name string, contents string) error {
	_, err := t.templates.New(name).Parse(contents)
	return err
}

func (t *textTemplate) Clone(funcs map[string]any) (TemplateEngine, error) {
	templates, err := t.templates.Clone()

	if err != nil {
		return nil, err
	}

	templates.Funcs(funcs)
	return &textTemplate{templates: templates}, nil
}

func (t *textTemplate) Execute(writer io.Writer, name string, data any) error {
	return t.templates.ExecuteTemplate(writer, name, data)
}
