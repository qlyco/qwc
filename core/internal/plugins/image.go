package plugins

import (
	"fmt"
	"image"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"

	"github.com/qlyco/qwc/core/internal/resources"
)

type Resolution struct {
	Width  int
	Height int
}

type ImagePlugin struct {
	rootDir string
}

func NewImagePlugin(rootDir string) *ImagePlugin {
	return &ImagePlugin{rootDir: rootDir}
}

func (*ImagePlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*ImagePlugin) PluginName() string {
	return "image"
}

func (plugin *ImagePlugin) Resolution(imageURL string) (Resolution, error) {
	imagePath, found := plugin.findImage(imageURL)

	if !found {
		return Resolution{}, fmt.Errorf(resources.ErrImageNotFound, imageURL)
	}

	file, err := os.Open(imagePath)

	if err != nil {
		return Resolution{}, fmt.Errorf(resources.ErrImageNotFound, imageURL)
	}

	defer file.Close()

	config, _, err := image.DecodeConfig(file)

	if err != nil {
		return Resolution{}, fmt.Errorf(resources.ErrImageNotReadable, imageURL)
	}

	return Resolution{Width: config.Width, Height: config.Height}, nil
}

func (plugin *ImagePlugin) findImage(imageURL string) (string, bool) {
	address, err := url.Parse(imageURL)

	if err != nil || address.Host != "" || address.Scheme != "" {
		return "", false
	}

	relativePath := filepath.FromSlash(strings.TrimPrefix(address.Path, resources.PathSeparator))

	if relativePath == "" || !filepath.IsLocal(relativePath) {
		return "", false
	}

	imagePath := filepath.Join(plugin.rootDir, resources.StaticDir, relativePath)
	info, err := os.Stat(imagePath)

	if err != nil || info.IsDir() {
		return "", false
	}

	return imagePath, true
}
