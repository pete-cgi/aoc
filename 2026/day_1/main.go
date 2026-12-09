package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type item struct {
	number int
	count  int
}

func countNumbers(nums []int) map[int]int {
	freq := make(map[int]int)
	for _, n := range nums {
		freq[n]++
	}
	return freq
}

func itemsFromCounts(freq map[int]int) []item {
	items := make([]item, 0, len(freq))
	for n, count := range freq {
		items = append(items, item{number: n, count: count})
	}
	return items
}

func topThree(freq map[int]int) []item {
	items := itemsFromCounts(freq)
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count > items[j].count
		}
		return items[i].number > items[j].number
	})

	if len(items) > 3 {
		items = items[:3]
	}
	return items
}

func bottomThree(freq map[int]int) []item {
	items := itemsFromCounts(freq)
	sort.Slice(items, func(i, j int) bool {
		if items[i].count != items[j].count {
			return items[i].count < items[j].count
		}
		return items[i].number < items[j].number
	})

	if len(items) > 3 {
		items = items[:3]
	}
	return items
}

func readNumbers(path string) ([]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var numbers []int
	scanner := bufio.NewScanner(file)

	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		n, err := strconv.Atoi(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid number %q: %w", line, text, err)
		}
		numbers = append(numbers, n)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return numbers, nil
}

func main() {
	if len(os.Args) > 2 {
		fmt.Fprintf(os.Stderr, "usage: %s [input-file]\n", os.Args[0])
		os.Exit(2)
	}

	inputPath := "input.txt"
	if len(os.Args) == 2 {
		inputPath = os.Args[1]
	}

	numbers, err := readNumbers(inputPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println("\nNumber of elements: ", len(numbers))

	freq := countNumbers(numbers)
	if len(freq) < 3 {
		fmt.Fprintln(os.Stderr, "\nI need at least three distinct numbers to produce the required answers")
		os.Exit(1)
	}

	topThreeValues := topThree(freq)
	fmt.Println("\nThe three most common elements are: ", topThreeValues)
	fmt.Println("\nThese three numbers multiplied together are: ", topThreeValues[0].number*topThreeValues[1].number*topThreeValues[2].number)

	bottomThreeValues := bottomThree(freq)
	fmt.Println("\nThe three least common elements are: ", bottomThreeValues)
	fmt.Println("\nThese three numbers multiplied together are: ", bottomThreeValues[0].number*bottomThreeValues[1].number*bottomThreeValues[2].number)
}
