# 🎄 Advent of Code 2026 🎄

Advent of Code challenges for 2026 implemented in Golang. Used to familiarise myself with Golang.

Based on the [project template from Spissable](https://github.com/Spissable/advent-of-go-template)

## Layout

Each day lives in `dayNN/`:

- `solve.go` — `SolvePuzzle1` and `SolvePuzzle2`, each `func (input string) (int, error)`.
- `solve_test.go` — asserts the worked example(s) and prints the answer.
- `input.txt` — your real puzzle input (git-ignored).
- `input_example.txt` — the example input (part 1), asserted against an expected result.
- `input_example_p2.txt` — optional: a different example input for part 2.

## Running

```bash
make day-01              # run tests with -v, prints the answer
make run day=1 puzzle=1  # print an answer without the test harness
```

`make run` is shorthand for `go run ./cmd/aoc <day> <puzzle>`, which always prints the result
(`go test` only surfaces output from passing tests under `-v`).

## Adding an example

Drop the example data into `dayNN/input_example.txt` (and `input_example_p2.txt` for a
part-2-specific example), then add an entry with the expected result to the `examples` table at
the top of the matching test function in `solve_test.go`.
