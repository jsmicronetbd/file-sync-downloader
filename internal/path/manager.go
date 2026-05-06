package path

import "os"

type Manager interface {
	Exists(path string) (bool, error)
	IsDir(path string) (bool, error)
	IsFile(path string) (bool, error)
	MakeDir(path string) error
	Move(src, dst string) error
}

type manager struct{}

func NewManager() Manager {
	return &manager{}
}

func (m *manager) Exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (m *manager) IsDir(path string) (bool, error) {
	ok, err := m.Exists(path)
	if err != nil || !ok {
		return false, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	return info.Mode().IsDir(), nil
}

func (m *manager) IsFile(path string) (bool, error) {
	ok, err := m.Exists(path)
	if err != nil || !ok {
		return false, err
	}

	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	return info.Mode().IsRegular(), nil
}

func (m *manager) MakeDir(path string) error {
	return os.MkdirAll(path, os.ModePerm)
}

func (m *manager) Move(src, dst string) error {
	return os.Rename(src, dst)
}
