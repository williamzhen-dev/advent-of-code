package main

import (
	"fmt"
	"log"
	"os"
)

type pos struct {
	x, y int
}

func (position *pos) move(direction byte) {
	switch direction {
	case '>':
		position.x++
	case '^':
		position.y--
	case '<':
		position.x--
	case 'v':
		position.y++
	}
}

func part1(directions []byte) int {
	var position pos
	visited := map[pos]struct{}{
		position: {},
	}

	for _, direction := range directions {
		position.move(direction)

		visited[position] = struct{}{}
	}

	return len(visited)
}

func part2(directions []byte) int {
	var santaPosition, roboPosition pos
	visited := map[pos]struct{}{
		santaPosition: {},
	}

	for i, direction := range directions {
		if i%2 == 0 {
			santaPosition.move(direction)
		} else {
			roboPosition.move(direction)
		}
		visited[santaPosition] = struct{}{}
		visited[roboPosition] = struct{}{}
	}

	return len(visited)
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	p1 := part1(data)
	p2 := part2(data)

	fmt.Println(p1, p2)
}
