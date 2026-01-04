package main

import (
	"fmt"
	"testing"
)

func TestEpub(t *testing.T) {
	for c := range Iterate("sample.epub") {
		fmt.Println(c)
	}
}
