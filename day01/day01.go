// Package day01 solves Advent of Code 2026, day 1.
package day01

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/brammitch/aoc-2026/internal/input"
)

func prepare(in string) (map[string]int, []string) {
	lines := input.Lines(in)

	// Create a frequency map
	counts := make(map[string]int)
	for _, line := range lines {
		counts[line]++
	}

	// Extract keys into a slice
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	return counts, keys
}

func getValue(keys []string) (int, error) {
	// Multiply first 3 values together
	value := 1
	for _, k := range keys[:3] {
		n, err := strconv.Atoi(k)
		if err != nil {
			return 0, fmt.Errorf("%q is not a valid integer: %w", k, err)
		}
		value = value * n
	}

	return value, nil
}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	counts, keys := prepare(in)

	// Comparison function, most occurrences to least
	comp := func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	}

	slices.SortFunc(keys, comp)

	value, err := getValue(keys)

	return value, err
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	counts, keys := prepare(in)

	// Comparison function, least occurrences to most
	comp := func(a, b string) int {
		return cmp.Compare(counts[a], counts[b])
	}

	slices.SortFunc(keys, comp)

	value, err := getValue(keys)

	return value, err
}
