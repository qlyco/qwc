package core

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/qlyco/qwc/core/internal/collections"
	"github.com/qlyco/qwc/core/internal/files"
	"github.com/qlyco/qwc/core/internal/rendering"
	"github.com/qlyco/qwc/core/internal/resources"
)

type Composer struct {
	rootDir         string
	address         *url.URL
	config          *files.Config
	collectionStore *collections.Store
	renderer        *rendering.Renderer
	plugins         map[string]Plugin
}

func Init(root string) error {
	return files.InitSite(root)
}

func New(root string, address *url.URL) (*Composer, error) {
	cfg, err := files.ReadConfigFile(root)

	if err != nil {
		return nil, err
	}

	if address == nil {
		address, err = ParseSiteURL(cfg.URL)

		if err != nil {
			return nil, err
		}
	}

	if !isSiteURL(address) {
		return nil, fmt.Errorf(resources.ErrInvalidSiteURL, address)
	}

	collectionStore := collections.NewStore(root, cfg.CollectionSize)

	composer := &Composer{
		rootDir:         root,
		address:         address,
		config:          cfg,
		collectionStore: collectionStore,
		plugins:         standardPlugins(root, address, collectionStore),
	}

	composer.renderer = rendering.NewRenderer(root, map[string]any{
		resources.PluginImportKeyword: composer.usePlugin,
	}, cfg.Markdown)

	return composer, nil
}

func ParseSiteURL(text string) (*url.URL, error) {
	address, err := url.Parse(text)

	if err != nil || !isSiteURL(address) {
		return nil, fmt.Errorf(resources.ErrInvalidSiteURL, text)
	}

	return address, nil
}

func isSiteURL(address *url.URL) bool {
	return (address.Scheme == resources.HTTPScheme || address.Scheme == resources.HTTPSScheme) && address.Host != ""
}

func (c *Composer) Address() *url.URL {
	return c.address
}

func (c *Composer) RegisterPlugins(pluginList ...Plugin) error {
	for _, plugin := range pluginList {
		err := c.RegisterPlugin(plugin)

		if err != nil {
			return err
		}
	}

	return nil
}

func (c *Composer) RegisterPlugin(plugin Plugin) error {
	if plugin == nil {
		return errors.New(resources.ErrNilPlugin)
	}

	author := plugin.PluginAuthor()
	name := plugin.PluginName()
	id := pluginID(plugin)

	if author == "" || name == "" {
		return fmt.Errorf(resources.ErrInvalidPluginID, id)
	}

	if strings.ToLower(author) == resources.StandardPluginPrefix {
		return fmt.Errorf(resources.ErrInvalidPluginID, id)
	}

	if strings.Contains(author, resources.PathSeparator) {
		return fmt.Errorf(resources.ErrInvalidPluginAuthor, author)
	}

	_, exists := c.plugins[id]

	if exists {
		return fmt.Errorf(resources.ErrPluginAlreadyRegistered, id)
	}

	c.plugins[id] = plugin
	return nil
}
