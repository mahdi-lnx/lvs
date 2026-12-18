package filepathutil

import (
	"os"
	"path/filepath"
)

// ResolveRootDir resolves path to an absolute directory path
//
// If path refers to a file, its parent directory is returned
func ResolveRootDir(path string) (string, error) {
	absRootPath, err := filepath.Abs(path)

	if err != nil {
		return "", err
	}

	stat, err := os.Stat(absRootPath)

	if err != nil {
		return "", err
	}

	if !stat.IsDir() {
		absRootPath = filepath.Dir(absRootPath)
	}

	return absRootPath, nil
}
