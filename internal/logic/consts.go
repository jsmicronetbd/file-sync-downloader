package logic

import (
	"errors"
	"fmt"
	"strings"
)

const storageFolder = "storage"

func isStoragePath(path string) bool {
	// Longer than `storageFolder` + slash
	if len(path) <= len(storageFolder)+1 {
		return false
	}

	return path[:len(storageFolder)+1] == storageFolder+"/"
}

var errTooShort = errors.New("path too short")
var errOutOfStoragePath = errors.New("path is outside of storage folder")

// expecting well-formed clean path
func extractPrimaryDir(path string) (string, error) {
	parts := strings.Split(path, "/")
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid path %s: %w", path, errTooShort)
	}
	if parts[0] != storageFolder || parts[1] == "" || parts[2] == "" {
		return "", fmt.Errorf("invalid path %s: %w", path, errOutOfStoragePath)
	}

	return parts[1] + "/" + parts[2], nil
}
