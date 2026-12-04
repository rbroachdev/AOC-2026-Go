package main

import (
	"fmt"
	"slices"
	"maps"
)

func day1_findTopThree() int {
	lines, err := readFile("./data/day1.txt")
	if err != nil {
		fmt.Println("Error reading file", err)
	}

	//Create map
	var mapOfNums map[string]int

	for _, value := range lines {
		if v, exists := mapOfNums[value]; exists {
			mapOfNums[value] = v + 1
		} else {
			mapOfNums[value] = 1
		}
	}

	
	return 0
}
