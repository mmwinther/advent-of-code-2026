package day01

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func SolvePuzzle1(input string) (int, error) {
	common := map[int]int{}
	for id := range strings.Lines(input) {
		val, err := strconv.Atoi(strings.TrimSpace(id))
		if err != nil {
			return 0, fmt.Errorf("parsing %q: %w", id, err)
		}
		common[val]++
	}
	mostCommon := slices.SortedFunc(maps.Keys(common), func(a, b int) int {
		return cmp.Compare(common[b], common[a]) // descending frequency
	})
	product := 1
	for _, id := range mostCommon[:3] {
		product *= id
	}
	return product, nil
}

func SolvePuzzle2(input string) (int, error) {
	common := map[int]int{}
	for id := range strings.Lines(input) {
		val, err := strconv.Atoi(strings.TrimSpace(id))
		if err != nil {
			return 0, fmt.Errorf("parsing %q: %w", id, err)
		}
		common[val]++
	}
	leastCommon := slices.SortedFunc(maps.Keys(common), func(a, b int) int {
		return cmp.Compare(common[a], common[b]) // ascending frequency
	})
	product := 1
	for _, id := range leastCommon[:3] {
		product *= id
	}
	return product, nil
}
