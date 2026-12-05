package main

import (
	"sort"
	"strconv"
)

type IDEntry struct {
	id    string
	count int
}

func day1_findTopThree(fileData []string) int {
	idsMap := formatDataAsMap(fileData)
	idsSlice := convertMapToSlice(idsMap)

	// Sort highest count to lowest
	sort.Slice(idsSlice, func(i, j int) bool {
		return idsSlice[i].count > idsSlice[j].count
	})

	// 4. Get top 3 and multiply
	first, _ := strconv.Atoi(idsSlice[0].id)
	second, _ := strconv.Atoi(idsSlice[1].id)
	third, _ := strconv.Atoi(idsSlice[2].id)

	return first * second * third
}

func day1_findBottomThree(fileData []string) int {
	idsMap := formatDataAsMap(fileData)
	idsSlice := convertMapToSlice(idsMap)

	// Sort lowest count to highest
	sort.Slice(idsSlice, func(i, j int) bool {
		return idsSlice[i].count < idsSlice[j].count
	})

	// 4. Get top 3 and multiply
	first, _ := strconv.Atoi(idsSlice[0].id)
	second, _ := strconv.Atoi(idsSlice[1].id)
	third, _ := strconv.Atoi(idsSlice[2].id)

	return first * second * third
}

func formatDataAsMap(fileData []string) map[string]int {
	// Define a map with counts of each number
	idsMap := make(map[string]int)

	for _, num := range fileData {
		if val, exists := idsMap[num]; exists {
			idsMap[num] = val + 1
		} else {
			idsMap[num] = 1
		}
	}
	return idsMap
}

func convertMapToSlice(input map[string]int) []IDEntry {
	idsSlice := make([]IDEntry, 0)

	for key, val := range input {
		idsSlice = append(idsSlice, IDEntry{
			id:    key,
			count: val,
		})
	}

	return idsSlice
}
