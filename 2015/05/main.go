package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func part1(str string) bool {
	var vowels int
	var hasDouble bool

	for i := 0; i < len(str); i++ {
		switch str[i] {
		case 'a', 'e', 'i', 'o', 'u':
			vowels++
		}

		if i == 0 {
			continue
		}

		switch str[i-1 : i+1] {
		case "ab", "cd", "pq", "xy":
			return false
		}

		if str[i] == str[i-1] {
			hasDouble = true
		}
	}

	return vowels >= 3 && hasDouble
}

func part2(str string) bool {
	var hasPair, hasSandwich bool
	firstSeen := make(map[string]int)

	for i := 0; i < len(str)-1; i++ {
		pair := str[i : i+2]

		if prev, ok := firstSeen[pair]; !ok {
			firstSeen[pair] = i
		} else if i-prev >= 2 {
			hasPair = true
		}

		if i+2 < len(str) && str[i] == str[i+2] {
			hasSandwich = true
		}
	}

	return hasPair && hasSandwich
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var p1, p2 int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if part1(line) {
			p1++
		}

		if part2(line) {
			p2++
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(p1, p2)
}
