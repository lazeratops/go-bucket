package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type item struct {
	id    int
	count int
}

func do(inputPath string, sortAscending bool) int {
	c, err := readCatalogue(inputPath)
	if err != nil {
		log.Fatal(err)
	}

	if len(c) < 3 {
		log.Fatal("expected at least 3 IDs!")
	}

	var items []item
	for k, v := range c {
		items = append(items, item{k, v})
	}

	slices.SortFunc(items, func(a, b item) int {
		if sortAscending {
			return cmp.Compare(a.count, b.count)
		}
		return cmp.Compare(b.count, a.count)
	})

	return items[0].id * items[1].id * items[2].id
}

func readCatalogue(inputPath string) (map[int]int, error) {
	file, err := os.Open(inputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	idCounts := make(map[int]int)

	for scanner.Scan() {
		txt := scanner.Text()
		id, err := strconv.Atoi(txt)
		if err != nil {
			return nil, fmt.Errorf("failed to parse ID: %w", err)
		}
		_, ok := idCounts[id]
		if !ok {
			idCounts[id] = 1
		} else {
			idCounts[id] += 1
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan input file: %w", err)
	}
	return idCounts, nil
}
