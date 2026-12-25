package day01

import (
	"AdventOfCode_2026/internal/aoc"
	"cmp"
	"slices"
)

func Part1(input string) any {
	numbers := aoc.Ints(input)
	res := 1

	counts := make(map[int]int)
	for _, num := range numbers {
		counts[num]++
	}

	unique := make([]int, 0, len(counts))
	for num := range counts {
		unique = append(unique, num)
	}

	slices.SortFunc(unique, func(a, b int) int {
		if res := cmp.Compare(counts[b], counts[a]); res != 0 {
			return res
		}
		return cmp.Compare(a, b)
	})

	nums := unique[:3]

	for _, num := range nums {
		res *= num
	}
	return res
}

func Part2(input string) any {
	numbers := aoc.Ints(input)
	res := 1

	counts := make(map[int]int)
	for _, num := range numbers {
		counts[num]++
	}

	unique := make([]int, 0, len(counts))
	for num := range counts {
		unique = append(unique, num)
	}

	slices.SortFunc(unique, func(a, b int) int {
		if res := cmp.Compare(counts[a], counts[b]); res != 0 {
			return res
		}
		return cmp.Compare(a, b)
	})

	nums := unique[:3]

	for _, num := range nums {
		res *= num
	}
	return res
}
