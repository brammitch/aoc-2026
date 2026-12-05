// Package day03 solves Advent of Code 2026, day 3.
package day03

import (
	"github.com/brammitch/aoc-2026/internal/input"
)

// point represents x and y on a grid.
type point struct {
	x, y int
}

// grid is a matrix starting at 0, 0 in the top left and increasing as it moves down and right.
type grid [][]rune

// validPoint reports whether a point can exist within a grid.
func (g grid) validPoint(p point) bool {
	return p.y >= 0 && p.x >= 0 && p.y < len(g) && p.x < len(g[0])
}

// at returns the rune in the grid at the given point.
func (g grid) at(p point) rune {
	return g[p.y][p.x]
}

// validPointAt reports whether the given point is valid, and represents the given rune.
func (g grid) validPointAt(p point, r rune) bool {
	return g.validPoint(p) && g.at(p) == r
}

// linesToGrid takes []string and converts it to a grid of runes.
func linesToGrid(rows []string) grid {
	g := make(grid, len(rows))
	for i, row := range rows {
		g[i] = []rune(row)
	}

	return g
}

// countGridSquares counts perfect squares in a grid.
func countGridSquares(g grid) int {
	count := 0

	for y, row := range g {
		for x := range row {
			if g[y][x] == '#' {
				topLeft := point{x: x, y: y}

				// Find matching '#' on the same row
				nextX := x + 1
				// Search the subGrid
				count += countSubGridSquares(g, topLeft, row, nextX, y)
			}
		}
	}

	return count
}

// countSubGridSquares starts at the topLeft point of a grid to find perfect squares.
func countSubGridSquares(g grid, topLeft point, row []rune, nextX, y int) int {
	count := 0

	for x2, r := range row[nextX:] {
		if r == '#' {
			topRight := point{x: nextX + x2, y: y}
			// Find the distance between the two X points on the row
			distance := topRight.x - topLeft.x
			// Create the theoretical bottomRight and bottomLeft points,
			// if this is indeed a square
			bottomLeft := point{x: topLeft.x, y: topLeft.y + distance}
			bottomRight := point{x: topRight.x, y: topRight.y + distance}
			if g.validPointAt(bottomLeft, '#') && g.validPointAt(bottomRight, '#') {
				count++
			}
		}
	}

	return count
}

// countRotatedGridSquares counts rotated squares in a grid.
func countRotatedGridSquares(g grid) int {
	count := 0

	for y, row := range g {
		for x := range row {
			// The top of the rotated square cannot be the first column on a row, nor the last
			isFirstCol := x == 0
			isLastCol := x == len(row)-1
			// It also cannot be on the last row
			isLastRow := y == len(g)-1
			if g[y][x] == '#' && !isFirstCol && !isLastCol && !isLastRow {
				top := point{x: x, y: y}
				// Get the distance from the X to the remainder of the column,
				// and from Y to the remainder of the rows, since that would
				// be the maximum area to search for rotated squares
				maxOffsetX, maxOffsetY := len(row)-x, len(g)-y
				count += countRotatedSubGridSquares(g, top, maxOffsetX, maxOffsetY)
			}
		}
	}

	return count
}

// countRotatedSubGridSquares starts at the top point of a grid to find rotated squares.
func countRotatedSubGridSquares(g grid, top point, maxOffsetX, maxOffsetY int) int {
	count := 0
	leftLimit := top.x

	for i := 1; i < maxOffsetX; i++ {
		bottomLimit := maxOffsetY - 1 - i
		maxJ := min(leftLimit, bottomLimit)
		for j := 1; j <= maxJ; j++ {
			right := point{x: top.x + i, y: top.y + j}
			bottom := point{x: right.x - j, y: right.y + i}
			left := point{x: top.x - j, y: top.y + i}
			if g.validPointAt(right, '#') && g.validPointAt(bottom, '#') && g.validPointAt(left, '#') {
				count++
			}
		}
	}

	return count
}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	lines := input.Lines(in)
	g := linesToGrid(lines)

	return countGridSquares(g), nil
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	lines := input.Lines(in)
	g := linesToGrid(lines)

	return countGridSquares(g) + countRotatedGridSquares(g), nil
}
