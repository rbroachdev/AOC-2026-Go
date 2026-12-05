package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"maps"
)

func main() {
	// fmt.Println("AOC 2026 in Golang")
	// lines, err := readFile("./data/day1.txt")
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println(lines)

	scores := map[string]int{"Charlie": 85, "Alice": 95, "Bob": 90}

	// Extract and sort keys in one step
	for _, k := range slices.Sorted(maps.Keys(scores)) {
		fmt.Printf("%s: %d\n", k, scores[k])
	}
}

func readFile(fileName string) ([]string, error) {
	lines := make([]string, 0)
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("Error reading filename: %s. Error: %s", fileName, err)
		return lines, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return lines, err
}
