package day01_test

import (
	"testing"

	"spissable/advent-of-go-template/day01"
	"spissable/advent-of-go-template/utils"
)

func TestSolvePuzzle1(t *testing.T) {
	examples := []struct {
		file string
		want int
	}{
		{"input_example.txt", 186276},
	}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day01.SolvePuzzle1(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle1(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle1(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day01.SolvePuzzle1(utils.ReadFile(t, "input.txt"))
	if err != nil {
		t.Fatalf("SolvePuzzle1: %v", err)
	}
	utils.LogResult(result)
}

func TestSolvePuzzle2(t *testing.T) {
	examples := []struct {
		file string
		want int
	}{
		{"input_example.txt", 193050},
	}
	for _, ex := range examples {
		t.Run(ex.file, func(t *testing.T) {
			got, err := day01.SolvePuzzle2(utils.ReadFile(t, ex.file))
			if err != nil {
				t.Fatalf("SolvePuzzle2(%s): %v", ex.file, err)
			}
			if got != ex.want {
				t.Errorf("SolvePuzzle2(%s) = %d, want %d", ex.file, got, ex.want)
			}
		})
	}

	result, err := day01.SolvePuzzle2(utils.ReadFile(t, "input.txt"))
	if err != nil {
		t.Fatalf("SolvePuzzle2: %v", err)
	}
	utils.LogResult(result)
}
