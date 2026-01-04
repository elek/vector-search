package main

import (
	"fmt"

	"github.com/pkg/errors"
)

type Read struct {
	File string `arg:""`
	Page int    `arg:""`
}

func (i Read) Run() error {
	sec, err := GetSection(i.File, i.Page)
	if err != nil {
		return errors.WithStack(err)
	}
	fmt.Println(sec)
	return nil
}

func GetSection(f string, sec int) (string, error) {
	reader := getReader(f)
	if reader == nil {
		return "", nil

	}
	content, err := reader()
	if err != nil {
		return "", err
	}
	splitter := SplitByPage(2000)

	for ix, p := range splitter(content) {
		if ix == sec {
			return p, nil
		}
	}
	return "", nil
}
