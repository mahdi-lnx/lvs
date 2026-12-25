package filepathutil

import (
	"path/filepath"
	"testing"
)

func TestValidateIgnorePatterns(t *testing.T) {
	type Test struct {
		name                string
		patterns            []string
		expectedNumOfErrors int
	}

	t.Run("validating valid patterns", func(t *testing.T) {
		tests := []Test{
			{
				name:     "directory name",
				patterns: []string{filepath.Join("node_modules")},
			},
			{
				name:     "wildcard extension",
				patterns: []string{filepath.Join("*.css")},
			},
			{
				name:     "wildcard prefix",
				patterns: []string{filepath.Join(".env.*")},
			},
			{
				name:     "relative nested path",
				patterns: []string{filepath.Join("assets", "css", "*.css")},
			},
			{
				name:     "wildcard directory",
				patterns: []string{filepath.Join("assets", "*", "*.js")},
			},
			{
				name:     "match everything",
				patterns: []string{filepath.Join("*")},
			},
			{
				name:     "multiple valid patterns",
				patterns: []string{".git", "*.swp", "*~", "node_modules"},
			},
			{
				name:     "empty pattern",
				patterns: []string{filepath.Join("")},
			},
			{
				name:     "empty slice",
				patterns: []string{},
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				t.Parallel()

				if err := ValidateIgnorePatterns(test.patterns); err != nil {
					t.Errorf("expected patterns %q to be valid, got %v", test.patterns, err)
				}
			})
		}
	})

	t.Run("validating invalid patterns", func(t *testing.T) {
		tests := []Test{
			{
				name:                "absolute path",
				patterns:            []string{t.TempDir()},
				expectedNumOfErrors: 1,
			},
			{
				name:                "unclosed character class",
				patterns:            []string{"file[abc"},
				expectedNumOfErrors: 1,
			},
			{
				name:                "incomplete character range",
				patterns:            []string{"file[a-].txt"},
				expectedNumOfErrors: 1,
			},
			{
				name:                "invalid nested path pattern",
				patterns:            []string{filepath.Join("assets", "file[abc")},
				expectedNumOfErrors: 1,
			},
			{
				name:                "mixed valid and invalid patterns",
				patterns:            []string{".git", "*.css", "file[abc", "file[a-].txt", "*~"},
				expectedNumOfErrors: 2,
			},
			{
				name:                "multiple invalid patterns",
				patterns:            []string{"file[abc", "file[]", "file[a-]"},
				expectedNumOfErrors: 3,
			},
			{
				name:                "absolute path and invalid glob pattern",
				patterns:            []string{t.TempDir(), "file[abc"},
				expectedNumOfErrors: 2,
			},
		}

		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				t.Parallel()

				err := ValidateIgnorePatterns(test.patterns)

				if err == nil {
					t.Fatalf("expected patterns %q to be invalid", test.patterns)
				}

				errs, ok := err.(interface{ Unwrap() []error })

				if !ok {
					t.Fatalf("could not inspect the length of %v", err)
				}

				if n := len(errs.Unwrap()); n != test.expectedNumOfErrors {
					t.Fatalf("expected the num of errors to be %d, got %d", test.expectedNumOfErrors, n)
				}

			})
		}
	})
}
