// Package day02 solves Advent of Code 2026, day 2.
package day02

import (
	"slices"
	"strings"

	"github.com/brammitch/aoc-2026/internal/input"
)

var waypoints = [6]string{"r", "o", "y", "g", "b", "v"}

// travelDistance returns the sum of the distance between each waypoint in the program
func travelDistance(program []string) (int, error) {
	travel := 0

	for _, p := range program {
		// Determine the starting index (inclusive) for the waypoint sub-slice
		waypointIndex := (travel % 6) + 1
		exists := slices.Contains(waypoints[waypointIndex:], p)
		if exists {
			// If the next point is within the current sub-slice,
			// the distance traveled is equal to the index + 1
			index := slices.Index(waypoints[waypointIndex:], p)
			travel += index + 1
		} else {
			// If the next point is not in the current sub-slice,
			// start from zero in a new waypoints slice and the
			// distance traveled will be the index + 1 + the
			// remainder of the previous waypoints slice
			index := slices.Index(waypoints[:], p)
			travel += index + 1 + len(waypoints) - waypointIndex
		}
	}

	return travel, nil
}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	lines := input.Lines(in)
	program := strings.Split(lines[0], "")
	return travelDistance(program)
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	lines := input.Lines(in)
	program := strings.Split(lines[0], "")

	// Create a frequency map
	counts := make(map[string]int)
	for _, p := range program {
		counts[p]++
	}

	maximizedProgram := []string{}

	start := waypoints[0]
	// Get the furthest point from the start to maximize the distance traveled,
	// which is looping all the way back to the start
	if counts[start] > 0 {
		for i := 0; i < counts[start]; i++ {
			maximizedProgram = append(maximizedProgram, start)
		}
		counts[start] = 0
	}

	// The next furthest point from the start would be the end,
	// then going through the waypoints in reverse order for each
	// subsequent point
	for i := 5; i > 0; i-- {
		point := waypoints[i]

		if counts[point] > 0 {
			for j := 0; j < counts[point]; j++ {
				maximizedProgram = append(maximizedProgram, point)
			}
			counts[point] = 0
		}
	}

	return travelDistance(maximizedProgram)
}
