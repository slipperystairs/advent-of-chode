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

func getKeys(intMap map[int]int, order string) []int {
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

func getMultiple(r io.Reader, order string) (int, error) {
	intMap, err := scanToMap(r)
	if err != nil {
		return 0, err
	}

	keys := getKeys(intMap, order)
	return keys[0] * keys[1] * keys[2], nil
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	ans1, err := getMultiple(bytes.NewReader(file), "desc")
	if err != nil {
		log.Fatal(err)
	}

	ans2, err := getMultiple(bytes.NewReader(file), "asc")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", ans1)
	fmt.Println("Part 2:", ans2)
}
