package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"spissable/advent-of-go-template/day01"
	"spissable/advent-of-go-template/day02"
	"spissable/advent-of-go-template/day03"
	"spissable/advent-of-go-template/day04"
	"spissable/advent-of-go-template/day05"
	"spissable/advent-of-go-template/day06"
	"spissable/advent-of-go-template/day07"
	"spissable/advent-of-go-template/day08"
	"spissable/advent-of-go-template/day09"
	"spissable/advent-of-go-template/day10"
	"spissable/advent-of-go-template/day11"
	"spissable/advent-of-go-template/day12"
)

type solver func(string) (int, error)

var solvers = map[[2]int]solver{
	{1, 1}:  day01.SolvePuzzle1,
	{1, 2}:  day01.SolvePuzzle2,
	{2, 1}:  day02.SolvePuzzle1,
	{2, 2}:  day02.SolvePuzzle2,
	{3, 1}:  day03.SolvePuzzle1,
	{3, 2}:  day03.SolvePuzzle2,
	{4, 1}:  day04.SolvePuzzle1,
	{4, 2}:  day04.SolvePuzzle2,
	{5, 1}:  day05.SolvePuzzle1,
	{5, 2}:  day05.SolvePuzzle2,
	{6, 1}:  day06.SolvePuzzle1,
	{6, 2}:  day06.SolvePuzzle2,
	{7, 1}:  day07.SolvePuzzle1,
	{7, 2}:  day07.SolvePuzzle2,
	{8, 1}:  day08.SolvePuzzle1,
	{8, 2}:  day08.SolvePuzzle2,
	{9, 1}:  day09.SolvePuzzle1,
	{9, 2}:  day09.SolvePuzzle2,
	{10, 1}: day10.SolvePuzzle1,
	{10, 2}: day10.SolvePuzzle2,
	{11, 1}: day11.SolvePuzzle1,
	{11, 2}: day11.SolvePuzzle2,
	{12, 1}: day12.SolvePuzzle1,
	{12, 2}: day12.SolvePuzzle2,
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: go run ./cmd/aoc <day> <puzzle>\n")
		os.Exit(2)
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "day must be an integer: %v\n", err)
		os.Exit(2)
	}
	puzzle, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "puzzle must be an integer: %v\n", err)
		os.Exit(2)
	}
	solve, ok := solvers[[2]int{day, puzzle}]
	if !ok {
		fmt.Fprintf(os.Stderr, "no solver for day %d puzzle %d\n", day, puzzle)
		os.Exit(2)
	}
	input, err := os.ReadFile(fmt.Sprintf("day%02d/input.txt", day))
	if err != nil {
		fmt.Fprintf(os.Stderr, "reading day %02d input: %v\n", day, err)
		os.Exit(1)
	}
	result, err := solve(strings.TrimSpace(string(input)))
	if err != nil {
		fmt.Fprintf(os.Stderr, "day %d puzzle %d: %v\n", day, puzzle, err)
		os.Exit(1)
	}
	fmt.Println(result)
}
