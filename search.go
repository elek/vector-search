package main

import (
	"context"
	"fmt"

	"github.com/pkg/errors"
	"github.com/qdrant/go-client/qdrant"
)

type Search struct {
	WithEmbedding
	Collection string `default:"search"`
	Text       string `arg:""`
}

func (s Search) Run() error {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: "localhost",
		Port: 6334,
	})
	defer client.Close()
	if err != nil {
		return errors.WithStack(err)
	}
	ctx := context.Background()

	embedding, err := s.GetEmbedding(s.Text)
	searchResult, err := client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: s.Collection,
		WithPayload:    qdrant.NewWithPayloadEnable(true),
		Query:          qdrant.NewQuery(embedding...),
	})
	if err != nil {
		return errors.WithStack(err)
	}

	for _, result := range searchResult {
		path := result.Payload["file"].GetStringValue()
		ln := result.Payload["page"].GetIntegerValue()

		fmt.Println(result.Id, result.Score)
		fmt.Println(path, ln)
		fmt.Println()
		sect, err := GetSection(path, int(ln))
		if err != nil {
			return errors.WithStack(err)
		}
		fmt.Println(sect)
		fmt.Println("-----")
	}
	return nil
}
