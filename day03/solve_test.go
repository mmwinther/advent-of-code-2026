package day03_test

import (
	"fmt"
	"testing"

	"mmwinther/advent-of-code-2026/day03"
	"mmwinther/advent-of-code-2026/utils"
)

func TestSolvePuzzle1(t *testing.T) {
	// Add the worked example(s) here, e.g. {"input_example.txt", 1234}.
	examples := []struct {
		file string
		want int
	}{
		{"input_example_1.txt", 1},
		{"input_example_2.txt", 1},
		{"input_example_3.txt", 1},
		{"input_example_4.txt", 1},
		{"input_example_5.txt", 2},
		{"input_example_6.txt", 2},
		{"input_example_7.txt", 2},
		{"input_example_8.txt", 2},
		{"input_example_9.txt", 5},
		{"input_example_10.txt", 30},
	}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day03.SolvePuzzle1(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle1(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle1(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day03.SolvePuzzle1(utils.ReadFile(t, "input.txt"))
	if err != nil {
		t.Fatalf("SolvePuzzle1: %v", err)
	}
	utils.LogResult(result)
}

func TestSolvePuzzle2(t *testing.T) {
	// Add the worked example(s) here, e.g. {"input_example.txt", 1234}.
	examples := []struct {
		file string
		want int
	}{
		{"input_example_1.txt", 1},
		{"input_example_2.txt", 1},
		{"input_example_3.txt", 1},
		{"input_example_5.txt", 2},
		{"input_example_6.txt", 2},
		{"input_example_11.txt", 1},
		{"input_example_12.txt", 6},
		{"input_example_13.txt", 6},
	}
	for _, ex := range examples {
		fmt.Println(ex.file)
		t.Run(ex.file, func(t *testing.T) {
			got, err := day03.SolvePuzzle2(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle2(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle2(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day03.SolvePuzzle2(utils.ReadFile(t, "input.txt"))
	if err != nil {
		t.Fatalf("SolvePuzzle2: %v", err)
	}
	utils.LogResult(result)
}
