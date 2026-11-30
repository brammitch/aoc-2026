// Package input holds parsing helpers shared by every day.
package input

import "strings"

// Lines splits puzzle input into lines, dropping the trailing newline
// that every Advent of Code input file ends with.
func Lines(s string) []string {
	return strings.Split(strings.TrimRight(s, "\n"), "\n")
}
