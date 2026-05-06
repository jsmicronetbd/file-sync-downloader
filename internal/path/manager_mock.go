package path

import (
	"os"
	"path/filepath"
	"strings"
)

type MockFileManager struct {
	paths map[string]bool
}

func NewMockFileManager(dirs, files []string) Manager {
	paths := make(map[string]bool)

	for _, dir := range dirs {
		dirSplit := strings.Split(filepath.Clean(dir), string(os.PathSeparator))
		for i := range dirSplit {
			paths[filepath.Join(dirSplit[0:i+1]...)] = true
		}
	}

	for _, file := range files {
		fileSplit := strings.Split(file, string(os.PathSeparator))
		for i := range fileSplit {
			paths[filepath.Join(fileSplit[0:i+1]...)] = i != len(fileSplit)-1
		}
	}

	return &MockFileManager{
		paths: paths,
	}
}

func (m *MockFileManager) Exists(path string) (bool, error) {
	_, ok := m.paths[path]
	return ok, nil
}

func (m *MockFileManager) IsDir(path string) (bool, error) {
	v, ok := m.paths[path]
	if !ok {
		return false, nil
	}
	return v, nil
}

func (m *MockFileManager) IsFile(path string) (bool, error) {
	v, ok := m.paths[path]
	if !ok {
		return false, nil
	}
	return !v, nil
}

func (m *MockFileManager) MakeDir(path string) error {
	return nil
}

func (m *MockFileManager) Move(src, dst string) error {
	return nil
}
