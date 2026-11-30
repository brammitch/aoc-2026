// Package day01 solves Advent of Code 2026, day 1.
package day01

import (
	"errors"

	"github.com/brammitch/aoc-2026/internal/input"
)

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	lines := input.Lines(in)
	return len(lines), nil
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	return 0, errors.New("not implemented")
}
