package day02

import (
	"cmp"
	"fmt"
	"slices"
)

func SolvePuzzle1(input string) (int, error) {
	var waypoints = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	const waypointCount = 6
	distanceSum := 0
	previous := waypoints['r']
	for _, instruction := range input {
		current, ok := waypoints[instruction]
		if !ok {
			return 0, fmt.Errorf("unknown instruction %q", instruction)
		}
		distanceStep := current - previous
		if distanceStep <= 0 {
			distanceStep = waypointCount + distanceStep
		}
		distanceSum += distanceStep
		previous = current
	}
	return distanceSum, nil
}

func SolvePuzzle2(input string) (int, error) {
	var rank = map[rune]int{'r': 0, 'v': 1, 'b': 2, 'g': 3, 'y': 4, 'o': 5}
	runes := []rune(input)
	slices.SortFunc(runes, func(a rune, b rune) int {
		return cmp.Compare(rank[a], rank[b])
	})
	return SolvePuzzle1(string(runes))
}
