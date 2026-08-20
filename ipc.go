package main

import (
	"os"
	"path/filepath"
	"strings"
)

const ipcFile = "mailto_ipc.txt"

func ipcDirectory() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base = os.TempDir()
	}
	if base == "" {
		base = "."
	}
	return filepath.Join(base, "MorenoMail")
}

func writeIPC(value string) error {
	directory := ipcDirectory()
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(directory, ipcFile), []byte(value), 0600)
}

func readIPC() (string, error) {
	path := filepath.Join(ipcDirectory(), ipcFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
		return "", removeErr
	}
	return strings.TrimSpace(string(data)), nil
}
