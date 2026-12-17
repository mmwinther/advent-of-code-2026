package day09_test

import (
	"testing"

	"spissable/advent-of-go-template/day09"
	"spissable/advent-of-go-template/utils"
)

func TestSolvePuzzle1(t *testing.T) {
	// Add the worked example(s) here, e.g. {"input_example.txt", 1234}.
	examples := []struct {
		file string
		want int
	}{}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day09.SolvePuzzle1(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle1(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle1(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day09.SolvePuzzle1(utils.ReadFile(t, "input.txt"))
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
	}{}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day09.SolvePuzzle2(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle2(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle2(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day09.SolvePuzzle2(utils.ReadFile(t, "input.txt"))
	if err != nil {
		t.Fatalf("SolvePuzzle2: %v", err)
	}
	utils.LogResult(result)
}
