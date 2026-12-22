// Package aoc provides shared helpers for puzzle solutions.
package aoc

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ReadInput reads the whole file and trims trailing newlines.
func ReadInput(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n"), nil
}

// Lines splits the input into lines.
func Lines(input string) []string {
	if input == "" {
		return nil
	}
	return strings.Split(input, "\n")
}

// Chars splits the input into characters.
func Chars(input string) []string {
	return strings.Split(input, "")
}

// Blocks splits the input into blocks separated by blank lines.
func Blocks(input string) []string {
	return strings.Split(input, "\n\n")
}

// Ints extracts all integers from a string (negative numbers supported).
func Ints(s string) []int {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r != '-' && (r < '0' || r > '9')
	})
	res := make([]int, 0, len(fields))
	for _, f := range fields {
		if n, err := strconv.Atoi(f); err == nil {
			res = append(res, n)
		}
	}
	return res
}

// Grid splits the input into a 2D grid of characters, one row per line.
// Empty lines become empty rows.
func Grid(input string) [][]string {
	lines := Lines(input)
	grid := make([][]string, len(lines))
	for i, line := range lines {
		grid[i] = Chars(line)
	}
	return grid
}

// SplitByEmptyLine returns the lines before the first empty line and the lines after it.
// If there is no empty line, after is nil.
func SplitByEmptyLine(input string) (before, after []string) {
	lines := Lines(input)
	for i, line := range lines {
		if line == "" {
			return lines[:i], lines[i+1:]
		}
	}
	return lines, nil
}

// Columns splits every non-blank line on whitespace and groups the values by position,
// so Columns(input)[i] holds the i-th value of each line.
// Shorter lines simply contribute nothing to the missing columns.
func Columns(input string) [][]string {
	var cols [][]string
	for _, line := range Lines(input) {
		for i, field := range strings.Fields(line) {
			if i == len(cols) {
				cols = append(cols, nil)
			}
			cols[i] = append(cols[i], field)
		}
	}
	return cols
}

// CommaSeparated joins all lines without a separator and splits the result on commas.
// Empty values (including a trailing one) are kept.
func CommaSeparated(input string) []string {
	return strings.Split(strings.Join(Lines(input), ""), ",")
}

// RandomInts returns length random integers in [0, max).
func RandomInts(length, max int) []int {
	res := make([]int, length)
	for i := range res {
		res[i] = rand.IntN(max)
	}
	return res
}

// OrderedInts returns 0..length-1 in ascending order, or length-1..0 if ascending is false.
func OrderedInts(length int, ascending bool) []int {
	res := make([]int, length)
	for i := range res {
		if ascending {
			res[i] = i
		} else {
			res[i] = length - 1 - i
		}
	}
	return res
}

// CountOccurrences returns the number of occurrences of target in nums.
func CountOccurrences(nums []int, target int) int {
	count := 0
	for _, num := range nums {
		if num == target {
			count++
		}
	}
	return count
}

func RainbowSort(lines []string, enc, dec *strings.Replacer) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = enc.Replace(l)
	}
	sort.Strings(out)
	for i, l := range out {
		out[i] = dec.Replace(l)
	}
	return out
}

func PrintGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(strings.Join(row, " "))
	}
}
