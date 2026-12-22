package day03

import (
	"AdventOfCode_2026/internal/aoc"
)

func Part1(input string) any {
	treeMap := aoc.Grid(input)

	counter := 0

	for row := range treeMap {
		for column := range treeMap[row] {
			counter = checkSquare(treeMap, row, column, counter)
		}
	}

	aoc.PrintGrid(treeMap)
	return counter
}

func checkSquare(treeMap [][]string, row int, column int, counter int) int {
	if treeMap[row][column] == "#" {
		for addition := 1; addition < (len(treeMap[row])-column) && addition < (len(treeMap[row])-row); addition += 1 {
			if treeMap[row][column+addition] == "#" && treeMap[row+addition][column] == "#" && treeMap[row+addition][column+addition] == "#" {
				counter++
			}
		}
		treeMap[row][column] = "."
	}
	return counter
}

func Part2(input string) any {
	return nil
}
