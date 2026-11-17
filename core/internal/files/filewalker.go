package files

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

func ListFiles(root string, extensions ...string) ([]string, error) {
	found := []string{}
	_, err := os.Stat(root)

	if errors.Is(err, fs.ErrNotExist) {
		return found, nil
	}

	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		isHidden := path != root && strings.HasPrefix(entry.Name(), resources.HiddenFilePrefix)

		if isHidden && entry.IsDir() {
			return filepath.SkipDir
		}

		if isHidden || entry.IsDir() || (len(extensions) > 0 && !slices.Contains(extensions, filepath.Ext(path))) {
			return nil
		}

		found = append(found, path)
		return nil
	})

	return found, err
}
