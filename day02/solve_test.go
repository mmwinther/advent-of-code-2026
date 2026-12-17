package day02_test

import (
	"spissable/advent-of-go-template/day02"
	"spissable/advent-of-go-template/utils"
	"testing"
)

func TestSolvePuzzle1(t *testing.T) {
	input := utils.ReadInput(t)
	result, err := day02.SolvePuzzle1(input)
	if err != nil {
		t.Fatalf("SolvePuzzle1: %v", err)
	}
	utils.LogResult(t, result)
}

func TestSolvePuzzle2(t *testing.T) {
	input := utils.ReadInput(t)
	result, err := day02.SolvePuzzle2(input)
	if err != nil {
		t.Fatalf("SolvePuzzle2: %v", err)
	}
	utils.LogResult(t, result)
}
