package day02

import (
	"fmt"
	"slices"
	"strings"
)

var waypoints = []string{"r", "o", "y", "g", "b", "v"}

func SolvePuzzle1(input string) int {
	distanceSum := 0
	previous := 0
	for instruction := range strings.SplitSeq(input, "") {
		current := slices.Index(waypoints, instruction)
		if current == -1 {
			fmt.Printf("Instruction %s not found in: %v\n", instruction, waypoints)
			return 0
		}
		fmt.Printf("previous %v current %v\n", previous, current)
		distanceStep := current - previous
		if distanceStep <= 0 {
			distanceStep = len(waypoints) + distanceStep
		}
		distanceSum += distanceStep
		previous = current
	}
	fmt.Printf("Distance sum %v\n", distanceSum)
	return distanceSum
}

func SolvePuzzle2(input string) int {
	// TODO: solve puzzle 2
	return 0
}
