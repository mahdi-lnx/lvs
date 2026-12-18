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
