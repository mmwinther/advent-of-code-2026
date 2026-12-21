package day03

import (
	"cmp"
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
	if input == "" {
		return 0, errors.New("no input")
	}
	type Coord struct {
		x int
		y int
	}
	trees := map[Coord]bool{}
	for y, line := range strings.Split(input, "\n") {
		for x, item := range line {
			if item == '#' {
				trees[Coord{x, y}] = true
			}
		}
	}
	squares := map[[4]Coord]bool{}
	for first := range trees {
		for second := range trees {
			if first.y < second.y || first.x < second.x {
				translation := Coord{second.x - first.x, second.y - first.y}
				third := Coord{first.x - translation.y, first.y + translation.x}
				fourth := Coord{second.x - translation.y, second.y + translation.x}
				candidate := []Coord{first, second, third, fourth}
				slices.SortFunc(candidate, func(a Coord, b Coord) int {
					if c := cmp.Compare(a.x, b.x); c != 0 {
						return c
					}
					return cmp.Compare(a.y, b.y)
				})
				var key [4]Coord
				copy(key[:], candidate)
				if !squares[key] && trees[third] && trees[fourth] {
					squares[key] = true
				}
			}
		}
	}
	return len(squares), nil
}
