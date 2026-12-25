package filepathutil

import (
	"errors"
	"fmt"
	"path/filepath"
)

// ValidateIgnorePatterns validates that each ignore pattern is relative
// and conforms to the glob syntax supported by [filepath.Match]
//
// If all patterns are valid it returns nil, otherwise
// it returns a combined error containing all validation failures
func ValidateIgnorePatterns(ignorePatterns []string) error {
	var errs []error

	for _, ignorePattern := range ignorePatterns {
		if filepath.IsAbs(ignorePattern) {
			errs = append(errs, fmt.Errorf("ignore pattern %q must be relative", ignorePattern))
		}

		if _, err := filepath.Match(ignorePattern, ""); err != nil {
			errs = append(errs, fmt.Errorf("ignore pattern %q is not valid: %w", ignorePattern, err))
		}
	}

	return errors.Join(errs...)
}
