package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPartOne(t *testing.T) {
	path := filepath.Join("testdata", "input.txt")
	res := do(path, false)
	require.Equal(t, 11420235, res)
}

func TestPartTwo(t *testing.T) {
	path := filepath.Join("testdata", "input.txt")
	res := do(path, true)
	require.Equal(t, 54025476, res)
}
