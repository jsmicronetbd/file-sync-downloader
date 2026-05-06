package path

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const maxDirsInc = 10
const maxFilesInc = 100

type Processor interface {
	PrepareDir(path string) (string, error)
	PrepareFilePath(path string) (string, error)
}

type processor struct {
	Manager
}

func NewProcessor(m Manager) Processor {
	return &processor{m}
}

func (p *processor) PrepareDir(path string) (string, error) {
	if path == "" {
		return "", nil
	}

	dirs := strings.Split(filepath.Clean(path), string(os.PathSeparator))

	// Copy original
	result := make([]string, len(dirs))
	copy(result, dirs)

OUTER:
	for i := 0; i < len(dirs); i++ {
		for v := 0; v < maxDirsInc; v++ {
			if v > 0 {
				result[i] = dirs[i] + "_" + strconv.Itoa(v)
			}

			subPath := filepath.Join(result[:i+1]...)

			// Check if path exists and create if not.
			ok, _ := p.Exists(subPath)
			if !ok {
				// Build the whole path
				fullPath := filepath.Join(result...)
				err := p.MakeDir(fullPath)
				if err != nil {
					return "", err
				}
				return fullPath, nil
			}

			// Check if path is a directory
			ok, _ = p.IsDir(subPath)
			if ok {
				continue OUTER
			}
		}

		// If we land here it means we could not create versioned subPath
		return "", fmt.Errorf("could not prepare dir: %s", path)
	}

	return filepath.Join(result...), nil
}

func (p *processor) PrepareFilePath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path is empty")
	}

	dir, file := filepath.Split(path)
	dir = filepath.Clean(dir)

	if dir == "" {
		return "", fmt.Errorf("path directory is empty: %s", path)
	}

	ok, _ := p.Exists(dir)
	if !ok {
		return "", fmt.Errorf("path directory is missing: %s", path)
	}

	baseName := filepath.Base(file)
	ext := filepath.Ext(baseName)
	if ext != "" {
		baseName = baseName[:len(baseName)-len(ext)]
	}

	fileName := baseName
	for v := 0; v < maxFilesInc; v++ {
		if v > 0 {
			fileName = baseName + "_" + strconv.Itoa(v)
		}

		filePath := filepath.Join(dir, fileName) + ext
		if ok, _ := p.Exists(filePath); !ok {
			return filePath, nil
		}
	}

	return "", fmt.Errorf("could not prepare file path: %s", path)
}
