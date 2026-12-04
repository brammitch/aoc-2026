// Package day03 solves Advent of Code 2026, day 3.
package day03

import (
	"github.com/brammitch/aoc-2026/internal/input"
)

type Point struct {
	X, Y int
}

type Grid [][]rune

func (g Grid) ValidPoint(p Point) bool {
	return p.Y >= 0 && p.X >= 0 && p.Y < len(g) && p.X < len(g)
}

func (g Grid) At(p Point) rune {
	return g[p.Y][p.X]
}

func linesToGrid(rows []string) Grid {
	rowCount := len(rows)
	colCount := len(rows[0])

	// Create a g of runes to represent the forest
	g := make(Grid, rowCount)
	for i := range rowCount {
		g[i] = make([]rune, colCount)

		for j, r := range rows[i] {
			g[i][j] = r
		}
	}

	return g
}

func findGridSquares(g Grid, count *int) {
	topLeft := Point{X: 0, Y: 0}

	for y, row := range g {
		for x := range row {
			if g[y][x] == '#' {
				topLeft = Point{X: x, Y: y}

				// Find matching '#' on the same row
				nextX := x + 1
				if len(row) > nextX {
					// Search the subGrid
					findSubGridSquares(g, count, topLeft, row, nextX, y)
				}
			}
		}
	}
}

func findSubGridSquares(g Grid, count *int, topLeft Point, row []rune, nextX, y int) {
	topRight := Point{X: 0, Y: 0}
	bottomLeft := Point{X: 0, Y: 0}
	bottomRight := Point{X: 0, Y: 0}

	for x2, r := range row[nextX:] {
		if r == '#' {
			topRight = Point{X: nextX + x2, Y: y}
			// Find the distance between the two X points on the row
			distance := topRight.X - topLeft.X
			// Create the theoretical bottomRight and bottomLeft points,
			// if this is indeed a square
			bottomLeft = Point{X: topLeft.X, Y: topLeft.Y + distance}
			bottomRight = Point{X: topRight.X, Y: topRight.Y + distance}
			if g.ValidPoint(bottomLeft) && g.ValidPoint(bottomRight) && g.At(bottomLeft) == '#' && g.At(bottomRight) == '#' {
				*count += 1
			}
		}
	}
}

func findRotatedGridSquares(g Grid, count *int) {
	top := Point{X: 0, Y: 0}

	for y, row := range g {
		for x := range row {
			// The top of the rotated square cannot be the first column on a row, nor the last
			isFirstCol := x == 0
			isLastCol := x == len(row)-1
			// It also cannot be on the last row
			isLastRow := y == len(g)-1
			if g[y][x] == '#' && !isFirstCol && !isLastCol && !isLastRow {
				top = Point{X: x, Y: y}
				// Get the distance from the X to the remainder of the column,
				// and from Y to the remainder of the rows, since that would
				// be the maximum area to search for rotated squares
				maxDistance := max(len(row)-x, len(g)-y)
				findRotatedSubGridSquares(g, count, top, maxDistance)
			}
		}
	}
}

func findRotatedSubGridSquares(g Grid, count *int, top Point, maxDistance int) {
	right := Point{X: 0, Y: 0}
	bottom := Point{X: 0, Y: 0}
	left := Point{X: 0, Y: 0}

	for i := 1; i < maxDistance; i++ {
		for j := 1; j < maxDistance; j++ {
			right = Point{X: top.X + i, Y: top.Y + j}
			bottom = Point{X: right.X - j, Y: right.Y + i}
			left = Point{X: top.X - j, Y: top.Y + i}
			if g.ValidPoint(right) && g.ValidPoint(bottom) && g.ValidPoint(left) && g.At(right) == '#' && g.At(bottom) == '#' && g.At(left) == '#' {
				*count += 1
			}
		}
	}
}

// Part1 solves the first half of the puzzle.
func Part1(in string) (int, error) {
	lines := input.Lines(in)
	g := linesToGrid(lines)

	squareCount := 0
	findGridSquares(g, &squareCount)

	return squareCount, nil
}

// Part2 solves the second half of the puzzle.
func Part2(in string) (int, error) {
	lines := input.Lines(in)
	g := linesToGrid(lines)

	squareCount := 0
	findGridSquares(g, &squareCount)
	findRotatedGridSquares(g, &squareCount)

	return squareCount, nil
}
