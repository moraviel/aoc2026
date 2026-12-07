package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"AdventOfCode_2026/days/day01"
	"AdventOfCode_2026/days/day02"
	"AdventOfCode_2026/days/day03"
	"AdventOfCode_2026/days/day04"
	"AdventOfCode_2026/days/day05"
	"AdventOfCode_2026/days/day06"
	"AdventOfCode_2026/days/day07"
	"AdventOfCode_2026/days/day08"
	"AdventOfCode_2026/days/day09"
	"AdventOfCode_2026/days/day10"
	"AdventOfCode_2026/days/day11"
	"AdventOfCode_2026/days/day12"
	"AdventOfCode_2026/internal/aoc"
)

type solver func(string) any

var days = map[int][2]solver{
	1:  {day01.Part1, day01.Part2},
	2:  {day02.Part1, day02.Part2},
	3:  {day03.Part1, day03.Part2},
	4:  {day04.Part1, day04.Part2},
	5:  {day05.Part1, day05.Part2},
	6:  {day06.Part1, day06.Part2},
	7:  {day07.Part1, day07.Part2},
	8:  {day08.Part1, day08.Part2},
	9:  {day09.Part1, day09.Part2},
	10: {day10.Part1, day10.Part2},
	11: {day11.Part1, day11.Part2},
	12: {day12.Part1, day12.Part2},
}

func main() {
	day := flag.Int("day", 0, "day number (1-12)")
	part := flag.Int("part", 0, "part: 1, 2, or 0 = both")
	example := flag.Bool("example", false, "run on example.txt instead of input.txt")
	flag.Parse()

	parts, ok := days[*day]
	if !ok {
		fmt.Fprintln(os.Stderr, "usage: go run . -day N [-part 1|2] [-example]")
		os.Exit(1)
	}

	file := "input.txt"
	if *example {
		file = "example.txt"
	}
	path := filepath.Join("days", fmt.Sprintf("day%02d", *day), file)
	input, err := aoc.ReadInput(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read", path+":", err)
		os.Exit(1)
	}

	for i, fn := range parts {
		if *part != 0 && *part != i+1 {
			continue
		}
		start := time.Now()
		res := fn(input)
		fmt.Printf("Day %02d Part %d: %v  (%s)\n", *day, i+1, res, time.Since(start))
	}
}
