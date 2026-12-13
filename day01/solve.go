package day01

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func SolvePuzzle1(input string) int {
	var common = map[int]int{}

	for id := range strings.Lines(input) {
		val, err := strconv.Atoi(strings.TrimSpace(id))
		if err != nil {
			fmt.Printf("Couldn't convert %s to int: %v\n", id, err)
			return 0
		}
		common[val] += 1
	}
	mostCommonIds := slices.SortedFunc(maps.Keys(common), func(a, b int) int {
		return cmp.Compare(common[b], common[a]) // descending
	})
	product := 1
	for _, id := range mostCommonIds[0:3] {
		product = product * id
	}
	fmt.Println("Result:", product)
	return product
}

func SolvePuzzle2(input string) int {
	var common = map[int]int{}

	for id := range strings.Lines(input) {
		val, err := strconv.Atoi(strings.TrimSpace(id))
		if err != nil {
			fmt.Printf("Couldn't convert %s to int: %v\n", id, err)
			return 0
		}
		common[val] += 1
	}
	leastCommonIds := slices.SortedFunc(maps.Keys(common), func(a, b int) int {
		return cmp.Compare(common[a], common[b]) // ascending
	})
	product := 1
	for _, id := range leastCommonIds[0:3] {
		product = product * id
	}
	fmt.Println("Result:", product)
	return product
}
