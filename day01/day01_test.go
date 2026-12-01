package day01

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
		{"part 1", "testdata/example.txt", Part1, 186276},
		{"part 2", "testdata/example.txt", Part2, 193050},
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
