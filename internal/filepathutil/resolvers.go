package filepathutil

import (
	"fmt"
	"net/url"
	"os"
	"path"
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

// FsPathToUrlPath converts a filesystem path to an escaped,
// root-relative URL path
//
// It returns an error if the target cannot be
// expressed as a local path relative to root
func FsPathToUrlPath(root string, target string) (string, error) {
	relPath, err := filepath.Rel(root, target)

	if err != nil {
		return "", err
	}

	if !filepath.IsLocal(relPath) {
		return "", fmt.Errorf("path %q is outside root %q", target, root)
	}
	relPath = path.Join("/", filepath.ToSlash(relPath))

	u := url.URL{
		Path: relPath,
	}

	return u.EscapedPath(), nil
}
