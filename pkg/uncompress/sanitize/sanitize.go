package sanitize

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Sanitize archive file pathing from "G305" (file traversal).
func ArchivePath(dirPath string, fileName string) (string, error) {
	destPath := filepath.Join(dirPath, fileName)
	if rel, err := filepath.Rel(filepath.Clean(dirPath), destPath); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return destPath, nil
	}

	return "", fmt.Errorf("content filepath is tainted: %s", fileName)
}
