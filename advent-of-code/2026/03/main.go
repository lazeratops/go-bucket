package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
)

const ground = '.'

func doPartOne(inputPath string) int {
	count, err := countSquares(inputPath, false)
	if err != nil {
		log.Fatal(err)
	}
	return count
}

func doPartTwo(inputPath string) int {
	count, err := countSquares(inputPath, true)
	if err != nil {
		log.Fatal(err)
	}
	return count
}

func countSquares(inputPath string, allowRotated bool) (int, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		log.Fatalf("failed to open input file: %v", err)
	}
	defer file.Close()

	forestMap, err := createForestMap(file)
	if err != nil {
		return -1, fmt.Errorf("failed to create forest map: %w", err)
	}
	totalSquares := 0
	for rowIdx, treePositions := range forestMap {
		for _, treeIdx := range treePositions {
			for priorRowIdx, priorTreePositions := range forestMap {
				// Look backwards, not forwards
				if priorRowIdx >= rowIdx {
					break
				}
				for _, priorTreeIdx := range priorTreePositions {
					if priorTreeIdx > treeIdx {
						continue
					}
					rowDist := rowIdx - priorRowIdx
					colDist := treeIdx - priorTreeIdx
					// p1
					if !allowRotated && colDist != 0 {
						continue
					}
					if hasTree(forestMap, priorRowIdx-colDist, priorTreeIdx+rowDist) &&
						hasTree(forestMap, rowIdx-colDist, treeIdx+rowDist) {
						totalSquares += 1
					}
				}
			}
		}
	}

	return totalSquares, nil
}

func hasTree(forestMap [][]int, row, col int) bool {
	if row < 0 || row >= len(forestMap) {
		return false
	}
	return slices.Contains(forestMap[row], col)
}

func createForestMap(r io.Reader) ([][]int, error) {
	scanner := bufio.NewScanner(r)
	var forestMap [][]int
	row := 0
	for scanner.Scan() {
		row++
		txt := scanner.Text()
		forestMap = append(forestMap, []int{})

		for currPos, c := range txt {
			if c == ground {
				continue
			}
			lastIdx := len(forestMap) - 1
			forestMap[lastIdx] = append(forestMap[lastIdx], currPos)

		}

	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan input file: %w", err)
	}
	return forestMap, nil
}
