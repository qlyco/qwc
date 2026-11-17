package template

import (
	"html/template"
	"io"

	"github.com/qlyco/qwc/core/internal/resources"
)

type htmlTemplate struct {
	templates *template.Template
}

func NewHTML(funcs map[string]any) TemplateEngine {
	templates := template.New(resources.SetTemplateName)
	templates.Funcs(funcs)
	return &htmlTemplate{templates: templates}
}

func (t *htmlTemplate) Parse(name string, contents string) error {
	_, err := t.templates.New(name).Parse(contents)
	return err
}

func (t *htmlTemplate) Clone(funcs map[string]any) (TemplateEngine, error) {
	templates, err := t.templates.Clone()

	if err != nil {
		return nil, err
	}

	templates.Funcs(funcs)
	return &htmlTemplate{templates: templates}, nil
}

func (t *htmlTemplate) Execute(writer io.Writer, name string, data any) error {
	return t.templates.ExecuteTemplate(writer, name, data)
}
