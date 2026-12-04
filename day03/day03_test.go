package day03

import (
	"os"
	"testing"
)

func TestExamples(t *testing.T) {
	tests := []struct {
		name string
		file string
		fn   func(string) (int, error)
		want int
	}{
		{"part 1 example 1", "testdata/example1.txt", Part1, 1},
		{"part 1 example 2", "testdata/example2.txt", Part1, 1},
		{"part 1 example 3", "testdata/example3.txt", Part1, 1},
		{"part 1 example 4", "testdata/example4.txt", Part1, 1},
		{"part 1 example 5", "testdata/example5.txt", Part1, 2},
		{"part 1 example 6", "testdata/example6.txt", Part1, 2},
		{"part 1 example 7", "testdata/example7.txt", Part1, 2},
		{"part 1 example 8", "testdata/example8.txt", Part1, 2},
		{"part 1 example 9", "testdata/example9.txt", Part1, 5},
		{"part 1 example 10", "testdata/example10.txt", Part1, 30},
		// {"part 2", "testdata/example.txt", Part2, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in, err := os.ReadFile(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			got, err := tt.fn(string(in))
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
