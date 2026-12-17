package utils

import "fmt"

// LogResult prints the result to stdout. Note that `go test` only surfaces
// stdout from passing tests when run with -v (as `make day-XX` does); use
// `go run ./cmd/aoc <day> <puzzle>` to print an answer without -v.
func LogResult(result int) {
	fmt.Printf("Result: %d\n", result)
}
