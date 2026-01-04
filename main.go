package main

import (
	"log"

	"github.com/alecthomas/kong"
)

type Cli struct {
	Import    Import    `cmd:""`
	Search    Search    `cmd:""`
	Embedding Embedding `cmd:""`
	Read      Read      `cmd:""`
}

func main() {
	ktx := kong.Parse(&Cli{})
	err := ktx.Run()
	if err != nil {
		log.Fatalf("%++v", err)
	}
}
