package utils

import (
	"os"
	"path/filepath"
)

// GetProjectRoot 尝试定位到项目的根路径（假设包含 go.mod）
func GetProjectRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		modPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(modPath); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir || parent == "" {
			break
		}
		dir = parent
	}
	return "", os.ErrNotExist
}

func GetConfigPath() (string, error) {
	root, err := GetProjectRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root,"config.yaml"), nil
}
