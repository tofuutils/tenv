package sanitize

import (
	"fmt"
	"path/filepath"
)

// Sanitize archive file pathing from "G305" (file traversal).
func ArchivePath(dirPath string, fileName string) (string, error) {
	destPath := filepath.Join(dirPath, fileName)
	if rel, err := filepath.Rel(dirPath, destPath); err == nil && filepath.IsLocal(rel) {
		return destPath, nil
	}

	return "", fmt.Errorf("content filepath is tainted: %s", fileName)
}
