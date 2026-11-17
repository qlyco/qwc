package plugins

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qlyco/qwc/core/internal/resources"
)

type jsonObject map[string]any
type jsonArray []any

type DataPlugin struct {
	rootDir string
}

func NewDataPlugin(rootDir string) *DataPlugin {
	return &DataPlugin{
		rootDir: rootDir,
	}
}

func (*DataPlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*DataPlugin) PluginName() string {
	return "data"
}

func (p *DataPlugin) Read(filename string) (any, error) {
	if !filepath.IsLocal(filename) {
		return nil, fmt.Errorf(resources.ErrDataFileOutside, filename)
	}

	if filepath.Ext(filename) != resources.JSONExtension {
		return nil, fmt.Errorf(resources.ErrDataFileNotJSON, filename)
	}

	content, err := os.ReadFile(filepath.Join(p.rootDir, resources.DataDir, filename))

	if err != nil {
		return nil, err
	}

	var value any
	err = json.Unmarshal(content, &value)

	if err != nil {
		return nil, err
	}

	switch typed := value.(type) {
	case map[string]any:
		return jsonObject(typed), nil
	case []any:
		return jsonArray(typed), nil
	default:
		return value, nil
	}
}

func (object jsonObject) String() string {
	return printJSON(object)
}

func (array jsonArray) String() string {
	return printJSON(array)
}

func printJSON(value any) string {
	data, err := json.Marshal(value)

	if err != nil {
		return err.Error()
	}

	return string(data)
}
