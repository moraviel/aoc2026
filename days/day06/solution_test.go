package day06

import (
	"testing"

	"AdventOfCode_2026/internal/aoc"
)

// Expected answers from the puzzle example (nil = test is skipped).
var (
	examplePart1 any = nil
	examplePart2 any = nil
)

func TestExample(t *testing.T) {
	input, err := aoc.ReadInput("example.txt")
	if err != nil || input == "" {
		t.Skip("example.txt is empty or missing")
	}
	check := func(name string, got, want any) {
		t.Run(name, func(t *testing.T) {
			if want == nil {
				t.Skip("expected answer not set")
			}
			if got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
	check("Part1", Part1(input), examplePart1)
	check("Part2", Part2(input), examplePart2)
}
