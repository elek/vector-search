package main

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/pkg/errors"
)

func ReadTxt(file string) func() (string, error) {
	return func() (string, error) {
		raw, err := os.ReadFile(file)
		if err != nil {
			return "", errors.WithStack(err)
		}
		return string(raw), nil
	}
}

func ReadEpub(file string) func() (string, error) {
	return func() (string, error) {
		workDir, err := os.MkdirTemp(os.TempDir(), "qdrant")
		if err != nil {
			return "", errors.WithStack(err)
		}
		defer os.RemoveAll(workDir)

		workFile := filepath.Join(workDir, "output.txt")

		command := exec.Command("ebook-convert", file, workFile)
		err = command.Run()
		if err != nil {
			return "", errors.WithStack(err)
		}
		raw, err := os.ReadFile(workFile)
		if err != nil {
			return "", errors.WithStack(err)
		}
		return string(raw), nil
	}
}
