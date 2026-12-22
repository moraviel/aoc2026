package aoc

import (
	"reflect"
	"testing"
)

func TestGrid(t *testing.T) {
	got := Grid("ab\n\ncd")
	want := [][]string{{"a", "b"}, {}, {"c", "d"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSplitByEmptyLine(t *testing.T) {
	before, after := SplitByEmptyLine("a\nb\n\nc\nd")
	if !reflect.DeepEqual(before, []string{"a", "b"}) || !reflect.DeepEqual(after, []string{"c", "d"}) {
		t.Errorf("got %q / %q", before, after)
	}
	before, after = SplitByEmptyLine("a\nb")
	if !reflect.DeepEqual(before, []string{"a", "b"}) || after != nil {
		t.Errorf("no separator: got %q / %q", before, after)
	}
}

func TestColumns(t *testing.T) {
	got := Columns("  1   2\n\n3 4  \n5")
	want := [][]string{{"1", "3", "5"}, {"2", "4"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCommaSeparated(t *testing.T) {
	got := CommaSeparated("a,b\nc,")
	want := []string{"a", "bc", ""}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestOrderedInts(t *testing.T) {
	if got := OrderedInts(3, true); !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Errorf("asc: got %v", got)
	}
	if got := OrderedInts(3, false); !reflect.DeepEqual(got, []int{2, 1, 0}) {
		t.Errorf("desc: got %v", got)
	}
}

func TestRandomInts(t *testing.T) {
	got := RandomInts(100, 5)
	if len(got) != 100 {
		t.Fatalf("len = %d", len(got))
	}
	for _, n := range got {
		if n < 0 || n >= 5 {
			t.Errorf("out of range: %d", n)
		}
	}
}

func TestInts(t *testing.T) {
	if got := Ints("x=-3, y=14 z"); !reflect.DeepEqual(got, []int{-3, 14}) {
		t.Errorf("got %v", got)
	}
}

func TestCountOccurrences(t *testing.T) {
	if got := CountOccurrences([]int{1, 2, 3, 3, 3, 4}, 3); got != 3 {
		t.Errorf("got %d, want 3", got)
	}
}
