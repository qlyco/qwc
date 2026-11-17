package rendering

import (
	"os"
	"path/filepath"

	"github.com/qlyco/qwc/core/internal/resources"
)

func WriteFile(path string, contents string) error {
	err := os.MkdirAll(filepath.Dir(path), resources.DirPermission)

	if err != nil {
		return err
	}

	return os.WriteFile(path, []byte(contents), resources.FilePermission)
}
