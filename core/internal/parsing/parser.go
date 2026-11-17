package parsing

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

func Parse(path string) (*FileData, error) {
	rawData, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	fileData, err := parseFile(rawData)

	if err != nil {
		return nil, fmt.Errorf(resources.ErrInvalidFrontMatter, path, err)
	}

	fileData.Path = path
	return fileData, nil
}

func parseFile(source []byte) (*FileData, error) {
	plainFile := FileData{Contents: template.HTML(source)}
	text := strings.TrimLeft(string(source), resources.WhiteSpaceList)

	afterStart, hasFrontMatter := strings.CutPrefix(text, resources.FrontMatterStartMarker)

	if !hasFrontMatter {
		return &plainFile, nil
	}

	frontMatter, content, found := strings.Cut(afterStart, resources.FrontMatterEndMarker)

	if !found {
		return &plainFile, nil
	}

	frontMatterJSON := fmt.Appendf(nil, resources.JSONFrontMatterFormat, strings.TrimSpace(frontMatter))
	fileData := FileData{Contents: template.HTML(strings.TrimLeft(content, resources.LineBreakList))}
	err := json.Unmarshal(frontMatterJSON, &fileData.Metadata)

	if err != nil {
		return nil, err
	}

	fileData.FrontMatter, err = readFrontMatter(fileData.Metadata)

	if err != nil {
		return nil, err
	}

	return &fileData, nil
}
