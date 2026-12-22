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
	return counter
}

func checkSquare(treeMap [][]string, row int, column int, counter int) int {
	if treeMap[row][column] == "#" {
		for addition := 1; addition < (len(treeMap[row])-column) && addition < (len(treeMap)-row); addition += 1 {
			if treeMap[row][column+addition] == "#" && treeMap[row+addition][column] == "#" && treeMap[row+addition][column+addition] == "#" {
				counter++
			}
		}
	}
	return counter
}

func Part2(input string) any {
	treeMap := aoc.Grid(input)

	counter := 0

	for row := range treeMap {
		for column := range treeMap[row] {
			counter = checkSquare(treeMap, row, column, counter)
			counter = checkRotatedSquare(treeMap, row, column, counter)
			treeMap[row][column] = "."
		}
	}

	return counter
}

func checkRotatedSquare(treeMap [][]string, row int, column int, counter int) int {
	if treeMap[row][column] == "#" {
		for additionY := 1; additionY < (len(treeMap) - row); additionY += 1 {
			for additionX := 1; additionX < (len(treeMap) - row); additionX += 1 {
				pointB := [2]int{row + additionY, column + additionX}
				pointC := [2]int{pointB[0] + additionX, pointB[1] + (-1 * additionY)}
				pointD := [2]int{pointC[0] + (-1 * additionY), pointC[1] + (-1 * additionX)}
				if 0 <= pointB[0] && pointB[0] < len(treeMap) && 0 <= pointB[1] && pointB[1] < len(treeMap) &&
					0 <= pointC[0] && pointC[0] < len(treeMap) && 0 <= pointC[1] && pointC[1] < len(treeMap) &&
					0 <= pointD[0] && pointD[0] < len(treeMap) && 0 <= pointD[1] && pointD[1] < len(treeMap) {
					if treeMap[pointB[0]][pointB[1]] == "#" && treeMap[pointC[0]][pointC[1]] == "#" && treeMap[pointD[0]][pointD[1]] == "#" {
						counter++
					}
				}
			}
		}
	}
	return counter
}
