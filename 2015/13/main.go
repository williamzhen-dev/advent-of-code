package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
)

type Graph map[string]map[string]int

func (g Graph) happiness(a, b string) int {
	return g[a][b] + g[b][a]
}

func (g Graph) optimalHappiness() (int, int) {
	var first string
	for person := range g {
		first = person
		break
	}

	visited := make(map[string]bool)
	p1, p2 := math.MinInt, math.MinInt

	var dfs func(string, int, int)
	dfs = func(person string, total, lowest int) {
		visited[person] = true
		defer delete(visited, person)

		if len(visited) == len(g) {
			last := g.happiness(person, first)
			total += last
			lowest = min(lowest, last)

			p1 = max(p1, total)
			p2 = max(p2, total-lowest)
			return
		}

		for next := range g[person] {
			if visited[next] {
				continue
			}

			score := g.happiness(person, next)
			dfs(next, total+score, min(lowest, score))
		}
	}

	dfs(first, 0, math.MaxInt)

	return p1, p2
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	graph := make(Graph)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var person, next, op string
		var happiness int

		line := strings.TrimSuffix(scanner.Text(), ".")

		_, err := fmt.Sscanf(line, "%s would %s %d happiness units by sitting next to %s", &person, &op, &happiness, &next)
		if err != nil {
			log.Fatal(err)
		}

		if graph[person] == nil {
			graph[person] = make(map[string]int)
		}

		if op == "lose" {
			happiness *= -1
		}

		graph[person][next] = happiness
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	p1, p2 := graph.optimalHappiness()

	fmt.Println(p1, p2)
}
