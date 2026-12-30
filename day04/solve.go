package day04

import (
	"slices"
	"strings"
)

const unknown = '?'

func compatible(chunk1 []rune, chunk2 []rune) bool {
	compat := true
	for i, _ := range chunk1 {
		if i >= len(chunk2) {
			break
		}
		if chunk1[i] != chunk2[i] && chunk1[i] != unknown && chunk2[i] != unknown {
			compat = false
			break
		}
	}
	return compat
}

func shortestRepeatingChunk(barcode string) string {
	for length, _ := range barcode {
		if length == 0 {
			continue
		}
		want := true
		chunk := barcode[:length]
		split := slices.Collect(slices.Chunk([]rune(barcode), length))
		for _, item := range split {
			if slices.ContainsFunc(split, func(s []rune) bool { return !compatible(item, s) }) {
				want = false
				break
			}
		}
		if want {
			return chunk
		}
	}
	return barcode
}

func SolvePuzzle1(input string) (int, error) {
	sum := 0
	for barcode := range strings.Lines(input) {
		chunk := shortestRepeatingChunk(strings.TrimSpace(barcode))
		sum += len(chunk)
	}
	return sum, nil
}

func SolvePuzzle2(input string) (int, error) {
	barcode := strings.ReplaceAll(input, "\n", "")
	return len(shortestRepeatingChunk(barcode)), nil
}
