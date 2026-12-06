package main

import (
	"sort"
)

// 1. Parse the program from day2.txt
// 2. Loop through each character of the program
// 3. r - 1, o - 2, y - 3, g - 4, b - 5, v - 6 (use cyclic ordering) my maintaining a current/next and getting the difference

func day2_part1(fileData []string) int {
	var waypointValues = map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
	const sequenceLength = 6
	totalDistance := 0
	current := waypointValues['r']
	var next int

	program := fileData[0] // Currently the input is only one line

	for _, waypoint := range []rune(program) {
		next = waypointValues[waypoint]
		totalDistance += forwardDistance(current, next, sequenceLength)
		current = next
	}

	return totalDistance
}

func day2_part2(fileData []string) int {
	var waypointValues = map[rune]int{
		'r': 6,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	input := fileData[0]

	chars := []rune(input)

	sort.Slice(chars, func(i, j int) bool {
		return waypointValues[chars[i]] > waypointValues[chars[j]]
	})

	const sequenceLength = 6
	totalDistance := 0
	current := waypointValues['r']
	var next int

	for _, waypoint := range chars {
		next = waypointValues[waypoint]
		totalDistance += forwardDistance(current, next, sequenceLength)
		current = next
	}

	return totalDistance

}

func forwardDistance(current, next int, sequenceLength int) int {
	distance := (next - current + sequenceLength) % sequenceLength

	if distance == 0 {
		return sequenceLength
	}

	return distance
}
