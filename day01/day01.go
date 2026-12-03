package main

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Part 1:
//
// You approach a group of Elves searching for the contraptions, gizmos, and apparatuses.
// They have had no luck searching through the hundreds of crates, but one of the Elves seems to recall that they used to have a lot of apparatuses and gizmos and contraptions.

// Maybe there's a faster way to find what they're looking for: identify the three most common IDs in the list. For example:
// 57
// 57
// 55
// 57
// 76
// 78
// 57
// 45
// 43
// 78
// 43
// 76
// 43
// 78
// 57
// 45
// 57
// 76
// 43
// 43
// 76

// In this list, the three most common IDs are 76, 57, and 43.
// Surely, these are the IDs for the gizmos, contraptions, and apparatuses! (Multiplying these IDs together gives 186276.)
// Analyze your list of IDs. What do you get if you multiply together the three IDs which appear most often?

// Part 2:

// That worked perfectly! The Elves quickly locate all the contraptions, apparatuses, and gizmos they need.
// While they're loaded onto the train, you go to help the Elves looking for the remaining three types of things they need: thingamabobs, thingamajigs, and screws.
// One of the Elves vaguely recalls her grandfather complaining about how he had to walk all the way across the shed every time he needed a thingamajig, thingamabob, or a screw, since there were always so few containers of each.
// This time, you'll need to identify the three least common IDs in the list. In the example list above, the three least common IDs are 45, 78, and 55; these multiply together to produce 193050.
// Analyze your list of IDs again. What do you get if you multiply together the three IDs which appear least often?

func getKeys(intMap map[int]int, order string) []int {
	// Collect keys and sort by their corresponding map values in descending order
	return slices.SortedFunc(maps.Keys(intMap), func(a, b int) int {
		if order == "asc" {
			return cmp.Compare(intMap[a], intMap[b])
		}
		return cmp.Compare(intMap[b], intMap[a])
	})
}

func scanToMap(r io.Reader) (map[int]int, error) {
	intMap := make(map[int]int)
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)
		if err != nil {
			return intMap, fmt.Errorf("invalid number %q: %w", line, err)
		}
		intMap[number]++
	}

	if err := scanner.Err(); err != nil {
		return intMap, err
	}

	return intMap, nil
} 

func part1(r io.Reader) (int, error) {
	intMap, err := scanToMap(r)
	if err != nil {
		return 0, err
	}

	keys := getKeys(intMap, "desc")
	return keys[0] * keys[1] * keys[2], nil
}

func part2(r io.Reader) (int, error) {
	intMap, err := scanToMap(r)
	if err != nil {
		return 0, err
	}

	keys := getKeys(intMap, "asc")
	return keys[0] * keys[1] * keys[2], nil
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	ans1, err := part1(bytes.NewReader(file))
	if err != nil {
		log.Fatal(err)
	}

	ans2, err := part2(bytes.NewReader(file))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", ans1)
	fmt.Println("Part 2:", ans2)
}
