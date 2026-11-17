package collections

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

type collectionPattern struct {
	static      bool
	key         string
	root        string
	pagesOnly   bool
	foldersOnly bool
	matcher     *regexp.Regexp
}

func parseCollectionPattern(name string) (*collectionPattern, error) {
	rest, isStatic := strings.CutPrefix(name, resources.StaticFolderVariable)

	if !isStatic {
		return parseContentPattern(name)
	}

	inside, hasSeparator := strings.CutPrefix(rest, resources.PathSeparator)

	if rest != "" && !hasSeparator {
		return nil, fmt.Errorf(resources.ErrInvalidCollection, name)
	}

	pattern, err := parseContentPattern(inside)

	if err != nil {
		return nil, fmt.Errorf(resources.ErrInvalidCollection, name)
	}

	if rest == resources.PathSeparator {
		pattern.foldersOnly = true
		pattern.key += resources.FolderPatternMarker
	}

	pattern.static = true
	pattern.pagesOnly = false
	pattern.key = fmt.Sprintf(resources.StaticPatternKeyFormat, resources.StaticFolderVariable, pattern.key)
	return pattern, nil
}

func parseContentPattern(name string) (*collectionPattern, error) {

	foldersOnly := strings.HasSuffix(name, resources.FolderPatternMarker)
	cleaned := path.Clean(name)

	if !filepath.IsLocal(cleaned) {
		return nil, fmt.Errorf(resources.ErrInvalidCollection, name)
	}

	if !strings.Contains(cleaned, resources.WildcardMarker) {
		cleaned = path.Join(cleaned, resources.WildcardMarker)
	}

	matcher, err := regexp.Compile(patternExpression(cleaned))

	if err != nil {
		return nil, fmt.Errorf(resources.ErrInvalidCollection, name)
	}

	key := cleaned

	if foldersOnly {
		key += resources.FolderPatternMarker
	}

	return &collectionPattern{
		key:         key,
		root:        patternRoot(cleaned),
		pagesOnly:   isPagesOnly(cleaned),
		foldersOnly: foldersOnly,
		matcher:     matcher,
	}, nil
}

func patternRoot(pattern string) string {
	before, _, _ := strings.Cut(pattern, resources.WildcardMarker)
	lastSeparator := strings.LastIndex(before, resources.PathSeparator)

	if lastSeparator < 0 {
		return ""
	}

	return before[:lastSeparator]
}

func isPagesOnly(pattern string) bool {
	return strings.Trim(path.Base(pattern), resources.WildcardMarker) == ""
}

func patternExpression(pattern string) string {
	return fmt.Sprintf(resources.PatternExpressionFormat, starExpressions.Replace(regexp.QuoteMeta(pattern)))
}

var starExpressions = strings.NewReplacer(
	regexp.QuoteMeta(resources.RecursiveFolderMarker), resources.RecursiveFolderExpression,
	regexp.QuoteMeta(resources.RecursiveMarker), resources.RecursiveExpression,
	regexp.QuoteMeta(resources.WildcardMarker), resources.WildcardExpression,
)
