package main

import (
	"fmt"

	"github.com/pkg/errors"
)

type Embedding struct {
	WithEmbedding
	Text string `arg:""`
}

func (e Embedding) Run() error {
	embedding, err := e.GetEmbedding(e.Text)
	if err != nil {
		return errors.WithStack(err)
	}
	fmt.Println(embedding)
	fmt.Println(len(embedding))
	return nil
}
