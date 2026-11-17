package files

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/qlyco/qwc/core/internal/resources"
)

func InitSite(rootDir string) error {
	configPath := filepath.Join(rootDir, resources.ConfigFileName)
	_, err := os.Stat(configPath)

	if err == nil {
		return fmt.Errorf(resources.ErrSiteExists, resources.ConfigFileName)
	}

	sourceDirs := []string{
		resources.ContentDir,
		resources.LayoutsDir,
		resources.IncludesDir,
		resources.StaticDir,
		resources.DataDir,
	}

	for _, sourceDir := range sourceDirs {
		err := os.MkdirAll(filepath.Join(rootDir, sourceDir), resources.DirPermission)

		if err != nil {
			return err
		}
	}

	return writeConfigFile(rootDir, NewConfig())
}

func PrepareTemporaryOutput(rootDir string) error {
	outputDir := filepath.Join(rootDir, resources.OutputsDir)
	backupDir := filepath.Join(rootDir, resources.BackupOutputDir)
	temporaryDir := filepath.Join(rootDir, resources.TemporaryOutputDir)

	err := os.RemoveAll(temporaryDir)

	if err != nil {
		return err
	}

	_, err = os.Stat(backupDir)

	if err == nil {
		err = restoreOrDropBackup(outputDir, backupDir)

		if err != nil {
			return err
		}
	}

	return os.MkdirAll(temporaryDir, resources.DirPermission)
}

func restoreOrDropBackup(outputDir string, backupDir string) error {
	_, err := os.Stat(outputDir)

	if errors.Is(err, fs.ErrNotExist) {
		return os.Rename(backupDir, outputDir)
	}

	return os.RemoveAll(backupDir)
}

func PublishTemporaryOutput(rootDir string) error {
	outputDir := filepath.Join(rootDir, resources.OutputsDir)
	backupDir := filepath.Join(rootDir, resources.BackupOutputDir)
	err := os.Rename(outputDir, backupDir)

	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	err = os.Rename(filepath.Join(rootDir, resources.TemporaryOutputDir), outputDir)

	if err != nil {
		restoreErr := os.Rename(backupDir, outputDir)

		if errors.Is(restoreErr, fs.ErrNotExist) {
			restoreErr = nil
		}

		return errors.Join(err, restoreErr)
	}

	return os.RemoveAll(backupDir)
}

func DiscardTemporaryOutput(rootDir string) error {
	return os.RemoveAll(filepath.Join(rootDir, resources.TemporaryOutputDir))
}

func RedirectOutputPath(rootDir string, outputPath string, writeDir string) string {
	relativePath, err := filepath.Rel(filepath.Join(rootDir, resources.OutputsDir), outputPath)

	if err != nil {
		return outputPath
	}

	return filepath.Join(rootDir, writeDir, relativePath)
}

func CopyStaticFiles(rootDir string, writeDir string) error {
	staticDir := filepath.Join(rootDir, resources.StaticDir)
	_, err := os.Stat(staticDir)

	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	return os.CopyFS(filepath.Join(rootDir, writeDir), os.DirFS(staticDir))
}

func PageURL(rootDir string, outputPath string) string {
	outputDir := filepath.Join(rootDir, resources.OutputsDir)
	relativePath, err := filepath.Rel(outputDir, outputPath)

	if err != nil {
		relativePath = outputPath
	}

	urlPath := fmt.Sprintf(resources.RootFilepathFormat, filepath.ToSlash(relativePath))

	if path.Base(urlPath) == resources.IndexFileName {
		urlPath = strings.TrimSuffix(urlPath, resources.IndexFileName)
	}

	pageAddress := url.URL{Path: urlPath}
	return pageAddress.EscapedPath()
}
