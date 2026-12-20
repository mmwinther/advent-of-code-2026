package day03

import (
	"errors"
	"slices"
	"strings"
)

func SolvePuzzle1(input string) (int, error) {
	if input == "" {
		return 0, errors.New("no input")
	}
	type Coord struct {
		x int
		y int
	}
	var trees []Coord
	for y, line := range strings.Split(input, "\n") {
		for x, item := range line {
			if item == '#' {
				trees = append(trees, Coord{x, y})
			}
		}
	}
	squareCount := 0
	for _, first := range trees {
		for _, second := range trees[1:] {
			if first.y == second.y && second.x > first.x {
				size := second.x - first.x
				if slices.Index(trees, Coord{first.x, first.y + size}) != -1 &&
					slices.Index(trees, Coord{second.x, second.y + size}) != -1 {
					squareCount++
				}
			}
		}
	}
	return squareCount, nil
}

func SolvePuzzle2(input string) (int, error) {
	// TODO: solve puzzle 2
	return 0, errors.New("not implemented")
}
