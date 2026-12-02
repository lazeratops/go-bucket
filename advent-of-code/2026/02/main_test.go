package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPartOne(t *testing.T) {
	path := filepath.Join("testdata", "input.txt")
	partOneRes, partTwoRes := do(path)
	require.Equal(t, 3415, partOneRes)
	require.Equal(t, 5467, partTwoRes)

}
