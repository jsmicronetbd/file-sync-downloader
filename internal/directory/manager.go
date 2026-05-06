package directory

import (
	"fmt"
	"github.com/micronetbd/file-sync-downloader/internal/path"
	"path/filepath"
)

type Manager interface {
	Move(src, dst string) error
}

type manager struct {
	pm path.Manager
}

func NewManager(pm path.Manager) Manager {
	return &manager{pm}
}

func (m *manager) Move(src, dst string) error {
	if src == "" || dst == "" {
		return fmt.Errorf("source or destination cannot be empty")
	}

	if ok, _ := m.pm.Exists(src); !ok {
		return fmt.Errorf("source directory %s does not exist", src)
	}

	parentDir := filepath.Dir(dst)
	if parentDir != "" {
		err := m.pm.MakeDir(parentDir)
		if err != nil {
			return fmt.Errorf("could not create parent directory %s: %w", parentDir, err)
		}
	}

	ok, _ := m.pm.Exists(dst)
	if !ok {
		err := m.pm.Move(src, dst)
		if err != nil {
			return fmt.Errorf("could not move directory %s to %s: %w", src, dst, err)
		}
		return nil
	}

	return fmt.Errorf("destination directory %s exists", dst)
}
