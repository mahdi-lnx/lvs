package filepathutil

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveRootDir(t *testing.T) {
	t.Run("resolving valid paths", func(t *testing.T) {
		rootDir := t.TempDir()

		t.Chdir(rootDir)

		f, err := os.CreateTemp(rootDir, "*.temp")

		if err != nil {
			t.Fatalf("failed to create a temp file: %v", err)
		}

		defer f.Close()

		tests := []struct {
			name           string
			unresolvedPath string
			resolvedPath   string
		}{
			{
				name:           "resolving an abs dir path",
				unresolvedPath: rootDir,
				resolvedPath:   rootDir,
			},
			{
				name:           "resolving an abs file path",
				unresolvedPath: f.Name(),
				resolvedPath:   rootDir,
			},
			{
				name:           "resolving a relative file path",
				unresolvedPath: filepath.Base(f.Name()),
				resolvedPath:   rootDir,
			},
			{
				name:           "resolving a relative dir path",
				unresolvedPath: ".",
				resolvedPath:   rootDir,
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				path, err := ResolveRootDir(test.unresolvedPath)
				if err != nil {
					t.Fatalf("expected err to be nil, got %v", err)
				}
				if path != test.resolvedPath {
					t.Fatalf("expected the resolved path to be %s, got %s", test.resolvedPath, path)
				}
			})
		}
	})

	t.Run("resolving invalid paths", func(t *testing.T) {
		rootDir := t.TempDir()
		t.Chdir(rootDir)

		tests := []struct {
			name        string
			invalidPath string
		}{
			{
				name:        "nonexistent dir",
				invalidPath: filepath.Join(rootDir, "temp"),
			},
			{
				name:        "nonexistent file",
				invalidPath: filepath.Join(rootDir, "temp.txt"),
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				path, err := ResolveRootDir(test.invalidPath)

				if !errors.Is(err, os.ErrNotExist) {
					t.Errorf("expected err to be file not exists, but got %v", err)
				}

				if path != "" {
					t.Errorf("expected the resolved path to be '', got %s", path)
				}
			})
		}
	})
}

func TestFsPathToUrlPath(t *testing.T) {
	root := t.TempDir() // used for specifying the root to all filePath

	type Test struct {
		name        string
		relFilePath string
		urlPath     string
	}

	t.Run("converting valid filepaths to url paths", func(t *testing.T) {

		tests := []Test{
			{
				name:        "file directly under root",
				relFilePath: "index.html",
				urlPath:     "/index.html",
			},
			{
				name:        "nested file",
				relFilePath: "components/buttons/LoadingButton.tsx",
				urlPath:     "/components/buttons/LoadingButton.tsx",
			},
			{
				name:        "path containing spaces",
				relFilePath: "some file.html",
				urlPath:     "/some%20file.html",
			},
			{
				name:        "path containing a hash",
				relFilePath: "img#1.png",
				urlPath:     "/img%231.png",
			},
			{
				name:        "path containing percent",
				relFilePath: "100%.html",
				urlPath:     "/100%25.html",
			},
			{
				name:        "root directory itself",
				relFilePath: ".",
				urlPath:     "/",
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				absFilePath := filepath.Join(root, test.relFilePath)

				urlPath, err := FsPathToUrlPath(root, absFilePath)

				if err != nil {
					t.Fatalf("expected err to be nil, got %v", err)
				}

				if urlPath != test.urlPath {
					t.Fatalf("expected the url path to be %q, got %q", test.urlPath, urlPath)
				}
			})
		}
	})

	t.Run("converting invalid filepaths to url paths", func(t *testing.T) {
		tests := []Test{
			{
				name:        "file outside root",
				relFilePath: "../index.html",
			},
			{
				name:        "file two directories above root",
				relFilePath: "../../index.html",
			},
			{
				name:        "file in sibling directory",
				relFilePath: "../styles/style.css",
			},
			{
				name:        "parent directory itself",
				relFilePath: "..",
			},
			{
				name:        "nested path escaping root",
				relFilePath: "components/../../index.html",
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				absFilePath := filepath.Join(root, test.relFilePath)

				_, err := FsPathToUrlPath(root, absFilePath)

				if err == nil {
					t.Fatalf("expected err to not be nil")
				}
			})
		}
	})
}
