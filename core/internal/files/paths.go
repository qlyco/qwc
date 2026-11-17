package files

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

func GetOutputPath(rootDir string, path string) string {
	relativePath, err := filepath.Rel(filepath.Join(rootDir, resources.ContentDir), path)

	if err != nil {
		relativePath = filepath.Base(path)
	}

	if filepath.Ext(relativePath) == resources.MarkdownExtension {
		relativePath = strings.TrimSuffix(relativePath, resources.MarkdownExtension)
		relativePath = fmt.Sprintf(resources.FilenameExtensionFormat, relativePath, resources.HTMLExtension)
	}

	return filepath.Join(rootDir, resources.OutputsDir, relativePath)
}
