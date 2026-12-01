// Package day01 solves Advent of Code 2026, day 1.
package day01

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/brammitch/aoc-2026/internal/input"
)

// ordering builds a comparison function for keys from their occurrence counts.
type ordering func(counts map[int]int) func(a, b int) int

// productOfThree returns the product of the first three distinct values in the input, as ordered by order.
func productOfThree(in string, order ordering) (int, error) {
	lines := input.Lines(in)

	// Create a frequency map
	counts := make(map[int]int)
	for _, line := range lines {
		num, err := strconv.Atoi(line)
		if err != nil {
			return 0, fmt.Errorf("%q is not a valid integer: %w", line, err)
		}
		counts[num]++
	}

	// Extract sorted keys into a slice
	sortedKeys := slices.SortedFunc(maps.Keys(counts), order(counts))

	if len(sortedKeys) < 3 {
		return 0, fmt.Errorf("need at least 3 distinct values, got %d", len(sortedKeys))
	}

	value := 1
	// Multiply first 3 values together
	for _, k := range sortedKeys[:3] {
		value *= k
	}

	return value, nil
}

// mostFirst orders keys from most occurrences to least.
func mostFirst(counts map[int]int) func(a, b int) int {
	return func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	}
}

// leastFirst orders keys from least occurrences to most.
func leastFirst(counts map[int]int) func(a, b int) int {
	return func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	}
}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	return productOfThree(in, mostFirst)
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	return productOfThree(in, leastFirst)
}
