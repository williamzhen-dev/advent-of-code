package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

func eggnog(containers []int, liters int) (int, int) {
	var combinations, minCombinations int
	minContainers := math.MaxInt

	var dfs func(int, int, int)
	dfs = func(index int, remaining int, count int) {
		if remaining == 0 {
			combinations++

			switch {
			case count < minContainers:
				minContainers = count
				minCombinations = 1
			case count == minContainers:
				minCombinations++
			}

			return
		}

		if remaining < 0 {
			return
		}

		for i := index; i < len(containers); i++ {
			if containers[i] > remaining {
				continue
			}

			dfs(i+1, remaining-containers[i], count+1)
		}
	}

	dfs(0, liters, 0)

	return combinations, minCombinations
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var containers []int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		n, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		containers = append(containers, n)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	p1, p2 := eggnog(containers, 150)

	fmt.Println(p1, p2)
}
