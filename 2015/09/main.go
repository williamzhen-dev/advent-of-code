package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
)

type Graph map[string]map[string]int

func (g Graph) addEdge(a, b string, dist int) {
	if g[a] == nil {
		g[a] = make(map[string]int)
	}
	if g[b] == nil {
		g[b] = make(map[string]int)
	}

	g[a][b] = dist
	g[b][a] = dist
}

func (g Graph) dfs(curr string, dist int, visited map[string]bool) (int, int) {
	visited[curr] = true
	defer delete(visited, curr)

	if len(visited) == len(g) {
		return dist, dist
	}

	shortest, longest := math.MaxInt, math.MinInt

	for next, distance := range g[curr] {
		if visited[next] {
			continue
		}

		short, long := g.dfs(next, dist+distance, visited)

		shortest = min(shortest, short)
		longest = max(longest, long)
	}

	return shortest, longest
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
		var a, b string
		var dist int

		_, err := fmt.Sscanf(scanner.Text(), "%s to %s = %d", &a, &b, &dist)
		if err != nil {
			log.Fatal(err)
		}

		graph.addEdge(a, b, dist)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	visited := make(map[string]bool)
	p1 := math.MaxInt
	p2 := math.MinInt

	for start := range graph {
		short, long := graph.dfs(start, 0, visited)
		p1 = min(p1, short)
		p2 = max(p2, long)
	}

	fmt.Println(p1, p2)
}
