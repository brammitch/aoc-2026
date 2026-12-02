# [Advent of Code for 2026](https://adventofcode.com/2026) in Go

## How to use this repo

Run all commands from the repo root; the steps use day 2 as the example

1. **Create the day:** `./new.sh 2` copies `_template/` to `day02/`.
2. **Register it:** in `cmd/aoc/main.go`, add the import `"github.com/brammitch/aoc-2026/day02"` and the map entry `2: {day02.Part1, day02.Part2},`.
3. **Add the example:** paste the puzzle's example input into `day02/testdata/example.txt`, and set `want` in `day02/day02_test.go` to the example's expected answer.
4. **Solve part 1:** write `Part1` in `day02/day02.go` and run `go test ./day02` until it passes.
5. **Run it on your input:** save your puzzle input to `day02/input.txt`, run `go run ./cmd/aoc 2`, and submit the answer.
6. **Solve part 2:** uncomment the part 2 row in the test table and set its `want`. If part 2 has a different example, save it as `testdata/example2.txt` and point the row at it. Then repeat steps 4 and 5 for `Part2`.
7. **Check and commit:** run `go vet ./...` and `go test ./...`, then commit.

## What is ignored, and why

Advent of Code asks that users not include their inputs or the puzzle text in a public repository, so two things are ignored:

* `dayNN/input.txt`: your puzzle input
* `dayNN/testdata/`: the example inputs, which are part of the puzzle text

On a fresh clone, `go test ./...` fails until you add the examples yourself (step 3), and `go run ./cmd/aoc N` fails until you add your input (step 5).

## Use of AI in this repo

I solve every puzzle myself, without AI assistance. Each `feat: dayNN` commit contains my own solutions as I wrote them, before any AI review.

AI is used for:

* **Scaffolding and tooling:** the module layout, day template, runner, and editor setup
* **Code review after a puzzle is solved:** to learn more idiomatic Go, I ask AI for a review of my finished solution and make the modifications myself; the `refactor:` commits contain those changes, including names and short snippets as recommended by AI
