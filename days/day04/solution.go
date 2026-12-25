package day04

import (
	"AdventOfCode_2026/internal/aoc"
)

func fits(line string, length int) bool {
	known := make([]byte, length)

	for i := range len(line) {
		c := line[i]
		if c == '?' {
			continue
		}
		p := i % length
		if known[p] != 0 && known[p] != c {
			return false
		}
		known[p] = c
	}

	return true
}

func Part1(input string) any {
	instructions := 0
	for _, line := range aoc.Lines(input) {
		length := 1
		for !fits(line, length) {
			length++
		}
		instructions += length
	}
	return instructions
}

func Part2(input string) any {
	return nil
}
