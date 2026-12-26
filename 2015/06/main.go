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
	var instr Instruction

	switch {
	case strings.HasPrefix(line, "turn on"):
		instr.command = "turn on"
	case strings.HasPrefix(line, "turn off"):
		instr.command = "turn off"
	case strings.HasPrefix(line, "toggle"):
		instr.command = "toggle"
	default:
		return instr, fmt.Errorf("Unknown instruction: %q", line)
	}

	_, err := fmt.Sscanf(line, instr.command+" %d,%d through %d,%d", &instr.x1, &instr.y1, &instr.x2, &instr.y2)
	if err != nil {
		return instr, fmt.Errorf("Invalid instruction %q: %w", line, err)
	}

	return instr, nil
}

func (g *Grid) apply(instr Instruction) {
	for x := instr.x1; x <= instr.x2; x++ {
		for y := instr.y1; y <= instr.y2; y++ {
			switch instr.command {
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
		instr, err := parseInstruction(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}

		grid.apply(instr)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(grid.totals())
}
