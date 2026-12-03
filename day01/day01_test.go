package main

import (
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	example := `
		57
		57
		55
		57
		76
		78
		57
		45
		43
		78
		43
		76
		43
		78
		57
		45
		57
		76
		43
		43
		76
	`

	got, err := getMultiple(strings.NewReader(example), "desc")
	if err != nil {
		t.Fatalf("part1() returned unexpected error: %v", err)
	}

	want := 186276
	if got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	example := `
		57
		57
		55
		57
		76
		78
		57
		45
		43
		78
		43
		76
		43
		78
		57
		45
		57
		76
		43
		43
		76
	`

	got, err := getMultiple(strings.NewReader(example), "asc")
	if err != nil {
		t.Fatalf("part1() returned unexpected error: %v", err)
	}

	want := 193050
	if got != want {
		t.Errorf("part1() = %d, want %d", got, want)
	}
}
