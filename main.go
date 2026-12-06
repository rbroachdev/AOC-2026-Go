package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := readFile("./data/day2.txt")
	if err != nil {
		fmt.Println("Error reading file", err)
		os.Exit(1)
	}
	_ = data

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
