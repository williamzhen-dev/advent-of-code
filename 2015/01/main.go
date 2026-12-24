package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var floor, basementPosition int

	for i, char := range data {
		switch char {
		case '(':
			floor++
		case ')':
			floor--
		default:
			continue
		}

		if basementPosition == 0 && floor == -1 {
			basementPosition = i + 1
		}
	}

	fmt.Println(floor, basementPosition)
}
