package main

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEpubRead(t *testing.T) {
	raw, err := ReadEpub("sample.epub")()
	require.NoError(t, err)
	fmt.Println(raw)
}
