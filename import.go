package main

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/qdrant/go-client/qdrant"
)

type Import struct {
	WithEmbedding
	WithQdrant
	File               string `arg:""`
	Collection         string `default:"search"`
	RecreateCollection bool   `default:"false"`
}

func (i Import) Run() error {

	stat, err := os.Stat(i.File)
	if err != nil {
		return errors.WithStack(err)
	}
	ctx := context.Background()
	return i.RunWithQdrant(func(client *qdrant.Client) error {
		if i.RecreateCollection {
			err := client.DeleteCollection(ctx, i.Collection)
			if err != nil {
				return errors.WithStack(err)
			}
			dt := qdrant.Datatype_Float32
			err = client.CreateCollection(ctx, &qdrant.CreateCollection{
				CollectionName: i.Collection,
				VectorsConfig: qdrant.NewVectorsConfig(
					&qdrant.VectorParams{
						Size:     1024,
						Datatype: &dt,
						Distance: qdrant.Distance_Cosine,
					}),
			})
			if err != nil {
				return errors.WithStack(err)
			}
		}

		if !stat.IsDir() {
			return i.Import(client, i.File)
		}

		return filepath.WalkDir(i.File, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}

			err = i.Import(client, path)
			if err != nil {
				fmt.Println("Import is failed", err.Error())
			}
			return nil
		})
	})
}

func getReader(file string) func() (string, error) {
	ext := filepath.Ext(file)
	var reader func() (string, error)
	switch ext {
	case ".epub":
		reader = ReadEpub(file)
	case ".txt":
		reader = ReadTxt(file)
	default:
		return nil
	}
	return reader
}

func falsePtr() *bool {
	a := false
	return &a
}
func (i Import) Import(client *qdrant.Client, file string) error {
	ctx := context.Context(context.Background())
	reader := getReader(file)
	if reader == nil {
		return nil
	}
	content, err := reader()
	if err != nil {
		return errors.WithStack(err)
	}
	fmt.Println("Importing", file)
	splitter := SplitByPage(2000)

	for ix, part := range splitter(content) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		embedding, err := i.GetEmbedding(part)
		if err != nil {
			return errors.WithStack(err)
		}
		operationInfo, err := client.Upsert(ctx, &qdrant.UpsertPoints{
			CollectionName: i.Collection,
			Points: []*qdrant.PointStruct{
				{
					Id:      qdrant.NewIDUUID(uuid.New().String()),
					Vectors: qdrant.NewVectors(embedding...),
					Payload: qdrant.NewValueMap(
						map[string]any{
							"file": file,
							"page": ix,
						}),
				},
			},
		})
		if err != nil {
			return errors.WithStack(err)
		}
		if operationInfo.Status == qdrant.UpdateStatus_Acknowledged {
			fmt.Print(".")
		} else {
			fmt.Println("x")
			fmt.Println(operationInfo.OperationId, operationInfo.Status)
		}

	}
	fmt.Println()
	return nil
}

func uintPtr(i int) *uint64 {
	var k uint64
	k = uint64(i)
	return &k
}
