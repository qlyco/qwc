package template

import "io"

type TemplateEngine interface {
	Parse(name string, contents string) error
	Clone(funcs map[string]any) (TemplateEngine, error)
	Execute(writer io.Writer, name string, data any) error
}
