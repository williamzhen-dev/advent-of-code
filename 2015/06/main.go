package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

const GRID_SIZE = 1000

type Grid struct {
	lights     [GRID_SIZE][GRID_SIZE]bool
	brightness [GRID_SIZE][GRID_SIZE]int
}

type Instruction struct {
	command        string
	x1, y1, x2, y2 int
}

func parseInstruction(line string) (Instruction, error) {
	var instruction Instruction

	switch {
	case strings.HasPrefix(line, "turn on"):
		instruction.command = "turn on"
	case strings.HasPrefix(line, "turn off"):
		instruction.command = "turn off"
	case strings.HasPrefix(line, "toggle"):
		instruction.command = "toggle"
	default:
		return instruction, fmt.Errorf("Unknown instruction: %q", line)
	}

	_, err := fmt.Sscanf(line, instruction.command+" %d,%d through %d,%d", &instruction.x1, &instruction.y1, &instruction.x2, &instruction.y2)
	if err != nil {
		return instruction, fmt.Errorf("Invalid instruction %q: %w", line, err)
	}

	return instruction, nil
}

func (g *Grid) apply(instruction Instruction) {
	for x := instruction.x1; x <= instruction.x2; x++ {
		for y := instruction.y1; y <= instruction.y2; y++ {
			switch instruction.command {
			case "turn on":
				g.lights[x][y] = true
				g.brightness[x][y]++
			case "turn off":
				g.lights[x][y] = false
				g.brightness[x][y] = max(g.brightness[x][y]-1, 0)
			case "toggle":
				g.lights[x][y] = !g.lights[x][y]
				g.brightness[x][y] += 2
			}
		}
	}
}

func (g *Grid) totals() (int, int) {
	var litLights, totalBrightness int

	for x := range g.lights {
		for y := range g.lights[x] {
			if g.lights[x][y] {
				litLights++
			}

			totalBrightness += g.brightness[x][y]
		}
	}

	return litLights, totalBrightness
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var grid Grid

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		instruction, err := parseInstruction(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		grid.apply(instruction)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(grid.totals())
}
