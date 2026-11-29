package filepathutil

import (
	"path/filepath"
	"strings"
)

// MatchAnyPath checks if any file-path pattern in patterns match the targetPath
func MatchAnyPath(patterns []string, targetPath string) (bool, error) {

	targetPath = filepath.Clean(targetPath)

	for _, pattern := range patterns {
		target := targetPath

		if !strings.ContainsRune(pattern, filepath.Separator) {
			// since pattern doesnt contain a seperator then we will
			// match it with the base-name of target
			target = filepath.Base(target)
		} else {
			// if the patttern does contain a seperator then we will clean it
			// and match it with the whole of targetPath
			//
			// note that doing this will also allow a targetPath of ".git" and
			// a pattern of "./.git" to also match
			pattern = filepath.Clean(pattern)
		}

		ok, err := filepath.Match(pattern, target)

		if err != nil {
			return false, err
		}

		if ok {
			return true, nil
		}
	}

	return false, nil
}
