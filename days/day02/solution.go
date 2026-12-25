package day02

import (
	"AdventOfCode_2026/internal/aoc"
	"strings"
)

func Part1(input string) int {
	instructions := aoc.Lines(input)[0]
	steps := 0
	const patern = "roygbv"
	c_position := 0

	for i := 0; i < len(instructions); i++ {
		target := strings.IndexByte(patern, instructions[i])
		step := (target - c_position + 6) % 6
		if step == 0 {
			step = 6
		}

		steps += step
		c_position = target
	}

	return steps
}

func Part2(input string) int {
	enc := strings.NewReplacer("r", "a", "o", "f", "y", "e", "g", "d", "b", "c", "v", "b")
	dec := strings.NewReplacer("a", "r", "b", "v", "c", "b", "d", "g", "e", "y", "f", "o")
	instructions := strings.Join(aoc.RainbowSort(aoc.Chars(input), enc, dec), "")
	steps := 0
	const patern = "roygbv"
	c_position := 0

	for i := 0; i < len(instructions); i++ {
		target := strings.IndexByte(patern, instructions[i])
		step := (target - c_position + 6) % 6
		if step == 0 {
			step = 6
		}

		steps += step
		c_position = target
	}

	return steps
}
