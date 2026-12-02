// Package day02 solves Advent of Code 2026, day 2.
package day02

import (
	"fmt"
	"strings"

	"github.com/brammitch/aoc-2026/internal/input"
)

const waypoints = "roygbv"
const waypointCount = len(waypoints)

// travelDistance returns the sum of the distance between each waypoint in the program.
func travelDistance(program string) (int, error) {
	travel := 0

	for _, r := range program {
		// Determine the starting index (inclusive) for the waypoint substring
		start := (travel % waypointCount) + 1
		if index := strings.IndexRune(waypoints[start:], r); index >= 0 {
			// If the next point is within the current substring,
			// the distance traveled is equal to the index + 1
			travel += index + 1
		} else {
			// If the next point is not in the current substring,
			// start from zero in a new waypoints string and the
			// distance traveled will be the index + 1 + the
			// remainder of the previous waypoints substring
			index = strings.IndexRune(waypoints, r)
			if index == -1 {
				return 0, fmt.Errorf("%q is not a valid waypoint", r)
			}
			travel += index + 1 + waypointCount - start
		}
	}

	return travel, nil
}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	lines := input.Lines(in)
	return travelDistance(lines[0])
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	lines := input.Lines(in)
	program := lines[0]

	// Create a frequency map
	counts := make(map[rune]int)
	for _, r := range program {
		if !strings.ContainsRune(waypoints, r) {
			return 0, fmt.Errorf("%q is not a valid waypoint", r)
		}
		counts[r]++
	}

	var maximizedProgram strings.Builder
	maximizedProgram.Grow(len(program))

	start := rune(waypoints[0])
	// Get the furthest point from the start to maximize the distance traveled,
	// which is looping all the way back to the start
	maximizedProgram.WriteString(strings.Repeat(string(start), counts[start]))

	// The next furthest point from the start would be the end,
	// then going through the waypoints in reverse order for each
	// subsequent point
	for i := waypointCount - 1; i > 0; i-- {
		point := rune(waypoints[i])
		maximizedProgram.WriteString(strings.Repeat(string(point), counts[point]))
	}

	return travelDistance(maximizedProgram.String())
}
