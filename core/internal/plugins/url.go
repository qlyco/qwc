package plugins

import (
	"net/url"
	"path"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

type URLPlugin struct {
	base *url.URL
}

func NewURLPlugin(base *url.URL) *URLPlugin {
	return &URLPlugin{
		base: base,
	}
}

func (*URLPlugin) PluginAuthor() string {
	return resources.StandardPluginPrefix
}

func (*URLPlugin) PluginName() string {
	return "url"
}

func (u *URLPlugin) Relative(path string) string {
	ref, valid := u.buildReference(path)

	if !valid {
		return path
	}

	return ref.String()
}

func (u *URLPlugin) Absolute(path string) string {
	ref, valid := u.buildReference(path)

	if !valid {
		return path
	}

	if u.base != nil {
		ref.Scheme = u.base.Scheme
		ref.Host = u.base.Host
	}

	return ref.String()
}

func (u *URLPlugin) basePath() string {
	if u.base == nil || u.base.Path == "" {
		return resources.PathSeparator
	}

	return u.base.Path
}

func (u *URLPlugin) buildReference(target string) (*url.URL, bool) {
	if target == "" {
		target = resources.PathSeparator
	}

	if !strings.HasPrefix(target, resources.PathSeparator) {
		return nil, false
	}

	ref, err := url.Parse(target)

	if err != nil || ref.Host != "" {
		return nil, false
	}

	joinedPath := path.Join(u.basePath(), ref.Path)

	if strings.HasSuffix(ref.Path, resources.PathSeparator) && !strings.HasSuffix(joinedPath, resources.PathSeparator) {
		joinedPath += resources.PathSeparator
	}

	ref.Path = joinedPath
	ref.RawPath = ""
	return ref, true
}
