package day02_test

import (
	"testing"

	"spissable/advent-of-go-template/day02"
	"spissable/advent-of-go-template/utils"
)

func TestSolvePuzzle1(t *testing.T) {
	// Add the worked example(s) here, e.g. {"input_example.txt", 1234}.
	examples := []struct {
		file string
		want int
	}{
		{"input_example_1.txt", 16},
		{"input_example_2.txt", 11},
		{"input_example_3.txt", 30},
		{"input_example_4.txt", 35},
	}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day02.SolvePuzzle1(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle1(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle1(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day02.SolvePuzzle1(utils.ReadFile(t, "input.txt"))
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
		{"input_example_p2_1.txt", 32},
		{"input_example_p2_2.txt", 33},
		{"input_example_p2_3.txt", 55},
		{"input_example_p2_4.txt", 103},
	}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day02.SolvePuzzle2(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle2(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle2(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day02.SolvePuzzle2(utils.ReadFile(t, "input.txt"))
	if err != nil {
		t.Fatalf("SolvePuzzle2: %v", err)
	}
	utils.LogResult(result)
}
