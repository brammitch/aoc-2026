// Package day02 solves Advent of Code 2026, day 2.
package day02

import (
	"errors"
	"slices"
	"strings"

	"github.com/brammitch/aoc-2026/internal/input"
)

var waypoints = [6]string{"r", "o", "y", "g", "b", "v"}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	lines := input.Lines(in)
	chars := strings.Split(lines[0], "")
	// Calculate the total travel of the robot
	travel := 0

	for _, c := range chars {
		// Determine the starting index (inclusive) for the waypoint sub-slice
		waypointIndex := (travel % 6) + 1
		exists := slices.Contains(waypoints[waypointIndex:], c)
		if exists {
			// If the next point is within the current sub-slice,
			// the distance travelled is equal to the index + 1
			index := slices.Index(waypoints[waypointIndex:], c)
			travel += index + 1
		} else {
			// If the next point is not in the current sub-slice,
			// start from zero in a new waypoints slice and the
			// distance travelled will be the index + 1 + the
			// remainder of the previous waypoints slice
			index := slices.Index(waypoints[:], c)
			travel += index + 1 + len(waypoints) - waypointIndex
		}
	}

	return travel, nil
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	return 0, errors.New("not implemented")
}
