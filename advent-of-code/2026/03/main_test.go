package main

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPartOne(t *testing.T) {
	path := filepath.Join("testdata", "input.txt")
	res := doPartOne(path)
	require.Equal(t, 285, res)
}

func TestPartTwo(t *testing.T) {
	path := filepath.Join("testdata", "input.txt")
	res := doPartTwo(path)
	require.Equal(t, 912, res)
}

func TestDummy(t *testing.T) {
	path := filepath.Join("testdata", "input_dummy.txt")
	res := doPartOne(path)
	require.Equal(t, 2, res)
}

func TestDummy2(t *testing.T) {
	path := filepath.Join("testdata", "input_dummy2.txt")
	res := doPartOne(path)
	require.Equal(t, 30, res)
}
