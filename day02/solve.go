package day02

import (
	"errors"
	"fmt"
)

var waypoints = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

const waypointCount = 6

func SolvePuzzle1(input string) (int, error) {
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
	// TODO: solve puzzle 2
	return 0, errors.New("not implemented")
}
