// Command aoc runs one day's solution against its puzzle input.
//
//	go run ./cmd/aoc 1
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/brammitch/aoc-2026/day01"
	"github.com/brammitch/aoc-2026/day02"
	"github.com/brammitch/aoc-2026/day03"
)

type solver func(input string) (int, error)

// days maps a day number to its Part1 and Part2 functions.
var days = map[int][2]solver{
	1: {day01.Part1, day01.Part2},
	2: {day02.Part1, day02.Part2},
	3: {day03.Part1, day03.Part2},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "aoc:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: aoc <day>")
	}
	day, err := strconv.Atoi(args[0])
	if err != nil {
		return fmt.Errorf("invalid day %q", args[0])
	}
	parts, ok := days[day]
	if !ok {
		return fmt.Errorf("day %d is not registered in cmd/aoc/main.go", day)
	}
	in, err := os.ReadFile(fmt.Sprintf("day%02d/input.txt", day))
	if err != nil {
		return err
	}
	for i, part := range parts {
		start := time.Now()
		got, err := part(string(in))
		elapsed := time.Since(start).Round(time.Microsecond)
		if err != nil {
			fmt.Printf("part %d: %v\n", i+1, err)
			continue
		}
		fmt.Printf("part %d: %d (%s)\n", i+1, got, elapsed)
	}
	return nil
}
