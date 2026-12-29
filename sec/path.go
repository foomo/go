package sec

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Filename joins a root directory with one or more path elements and ensures the resulting path is safely within the root.
//
// The check is purely lexical: it does not resolve symbolic links, so a link inside root may still point outside of it.
// Use [os.Root] to guard against symlink escapes.
func Filename(root string, elem ...string) (string, error) {
	if root == "" {
		return "", fmt.Errorf("root required")
	}

	if strings.ContainsRune(root, '\x00') {
		return "", fmt.Errorf("null byte in root path")
	}

	for _, e := range elem {
		if strings.ContainsRune(e, '\x00') {
			return "", fmt.Errorf("null byte in path element")
		}
	}

	fullPath := filepath.Join(root, filepath.Join(elem...))
	cleanPath := filepath.Clean(fullPath)

	// Must stay within root after cleaning
	rel, err := filepath.Rel(root, cleanPath)
	if err != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("path traversal attempt")
	}

	return cleanPath, nil
}
