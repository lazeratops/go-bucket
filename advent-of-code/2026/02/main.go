package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"os"
)

type color rune

var colorPositions = map[color]int{
	'r': 1,
	'o': 2,
	'y': 3,
	'g': 4,
	'b': 5,
	'v': 6,
}

func do(inputPath string) (int, int) {
	file, err := os.Open(inputPath)
	if err != nil {
		log.Fatalf("failed to open input path: %v", err)
	}
	defer file.Close()

	partOneDistance := 0
	var currColor color
	currColor = 'r'

	counts := map[color]int{
		'r': 1,
	}

	reader := bufio.NewReader(file)
	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if errors.Is(err, io.EOF) {
				partTwoDistance := calcMaxDistance(counts)
				return partOneDistance, partTwoDistance
			}
			log.Fatalf("failed to read rune: %v", err)
		}
		newColor := parsePosition(r)
		counts[newColor] += 1
		current := colorPositions[currColor]

		new := colorPositions[newColor]
		if newColor == currColor {
			partOneDistance += len(colorPositions)
			continue
		}

		diff := new - current
		travel := diff
		if travel < 0 {
			travel = len(colorPositions) - current + new
		}
		partOneDistance += travel
		currColor = newColor
	}
}

func calcMaxDistance(counts map[color]int) int {
	totalMarkers := len(colorPositions)
	totalInstructions := -1
	nearest := 0
	for c, v := range counts {
		totalInstructions += v
		if c != 'r' && (nearest == 0 || colorPositions[c] < nearest) {
			nearest = colorPositions[c]
		}
	}
	partTwoDistance := totalMarkers * totalInstructions
	if nearest == 0 {
		return partTwoDistance
	}
	remainingJoins := totalMarkers + 1 - nearest
	partTwoDistance -= remainingJoins
	return partTwoDistance
}

func parsePosition(t rune) color {
	return color(t)
}
