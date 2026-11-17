package files

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/qlyco/qwc/core/internal/parsing"
	"github.com/qlyco/qwc/core/internal/resources"
)

type Config struct {
	URL            string                   `json:"url"`
	PageSize       int                      `json:"page_size"`
	CollectionSize int                      `json:"collection_size"`
	Markdown       parsing.MarkdownSettings `json:"markdown"`
}

func NewConfig() *Config {
	return &Config{
		URL:            resources.SiteURLDefault,
		PageSize:       resources.PageSizeDefault,
		CollectionSize: resources.CollectionSizeDefault,
	}
}

func ReadConfigFile(rootDir string) (*Config, error) {
	filePath := filepath.Join(rootDir, resources.ConfigFileName)
	data, err := os.ReadFile(filePath)

	if err != nil {
		return nil, fmt.Errorf(resources.ErrConfigNotReadable, filePath, err)
	}

	var cfg Config
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&cfg)

	if err != nil {
		return nil, fmt.Errorf(resources.ErrConfigNotReadable, filePath, err)
	}

	if cfg.URL == "" {
		cfg.URL = resources.SiteURLDefault
	}

	return &cfg, nil
}

func writeConfigFile(rootDir string, cfg *Config) error {
	filePath := filepath.Join(rootDir, resources.ConfigFileName)
	data, err := json.MarshalIndent(cfg, resources.BlankMarker, resources.TabMarker)

	if err != nil {
		return err
	}

	return os.WriteFile(filePath, data, resources.FilePermission)
}
