package main

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSplit(t *testing.T) {
	file, err := os.ReadFile("ersek.txt")
	require.NoError(t, err)
	for i, page := range SplitByPage(string(file), 4000) {
		fmt.Println(i, "----------------")
		fmt.Println(page)
	}
}
