package main

import (
	"os"
	"path/filepath"
)

func getAppDir() (string, error) {
	// Saat pengembangan, gunakan folder proyek Go.
	workingDir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	if _, err := os.Stat(filepath.Join(workingDir, "go.mod")); err == nil {
		return workingDir, nil
	}

	// Saat aplikasi dijalankan sebagai .exe,
	// gunakan folder tempat file executable berada.
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}

	return filepath.Dir(exePath), nil
}
