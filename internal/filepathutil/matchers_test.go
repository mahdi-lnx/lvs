package filepathutil

import (
	"testing"
)

func TestMatchAnyPath(t *testing.T) {
	testPathPatterns := []string{
		"./.git",
		".env",
		".env.*",
		"node_modules",
		"./subdir/*.txt",
	}

	tests := []struct {
		name       string
		targetPath string
		match      bool
	}{
		{
			name:       "match .git in the current dir",
			targetPath: ".git",
			match:      true,
		},
		{
			name:       "match .env file in the current dir",
			targetPath: "./.env",
			match:      true,
		},
		{
			name:       "match the .env file in the subdir dir",
			targetPath: "./subdir/.env",
			match:      true,
		},
		{
			name:       "match a local .env file in the current dir",
			targetPath: "./.env.local",
			match:      true,
		},
		{
			name:       "match a local .env file in the subdir dir",
			targetPath: "./subdir/.env.local",
			match:      true,
		},
		{
			name:       "match a txt file in the subidr/ dir",
			targetPath: "./subdir/file.txt",
			match:      true,
		},
		{
			name:       "match node_modules in the current dir",
			targetPath: "././node_modules",
			match:      true,
		},
		{
			name:       "match nested node_modules",
			targetPath: "./subdir/node_modules",
			match:      true,
		},
		{
			name:       "match a prod .env file in the parent dir",
			targetPath: "../.env.prod",
			match:      true,
		},
		{
			name:       "dont match a nested .git",
			targetPath: "./subdir/.git",
			match:      false,
		},
		{
			name:       "dont match a nested .git",
			targetPath: "./subdir/.git",
			match:      false,
		},
		{
			name:       "dont match a txt file in the current dir",
			targetPath: "./file.txt",
			match:      false,
		},
		{
			name:       "dont match a txt file a nested dir other than subdir",
			targetPath: "./subdir2/file.txt",
			match:      false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ok, err := MatchAnyPath(testPathPatterns, test.targetPath)

			if err != nil {
				t.Fatalf("expected err to be nil, got %v", err)
			}

			if !ok && test.match {
				t.Fatalf("expected %s to be a matched path in %v", test.targetPath, testPathPatterns)
			}

			if ok && !test.match {
				t.Fatalf("expected %s to not be a matched path in %v", test.targetPath, testPathPatterns)
			}
		})
	}
}
