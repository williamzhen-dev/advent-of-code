package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"unicode"
)

type Instruction struct {
	op string
	a  string
	b  string
}

type Circuit struct {
	instructions map[string]Instruction
	signals      map[string]uint16
}

func newCircuit() *Circuit {
	return &Circuit{
		instructions: make(map[string]Instruction),
		signals:      make(map[string]uint16),
	}
}

func isWire(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}

	return true
}

func (c *Circuit) addInstruction(line string) error {
	expr, target, found := strings.Cut(line, "->")
	if !found {
		return fmt.Errorf("Invalid instruction: %q", line)
	}

	target = strings.TrimSpace(target)

	var instr Instruction
	fields := strings.Fields(expr)

	switch {
	case len(fields) == 1:
		instr.a = fields[0]
	case len(fields) == 2:
		instr.op = fields[0]
		instr.a = fields[1]
	case len(fields) == 3:
		instr.a = fields[0]
		instr.op = fields[1]
		instr.b = fields[2]
	default:
		return fmt.Errorf("Invalid instruction: %q", line)
	}

	c.instructions[target] = instr
	return nil
}

func (c *Circuit) resolve(s string) (uint16, error) {
	if !isWire(s) {
		n, err := strconv.ParseUint(s, 10, 16)
		if err != nil {
			return 0, fmt.Errorf("Invalid signal: %q", s)
		}

		return uint16(n), nil
	}

	if value, ok := c.signals[s]; ok {
		return value, nil
	}

	instr, ok := c.instructions[s]
	if !ok {
		return 0, fmt.Errorf("Undefined wire: %q", s)
	}

	a, err := c.resolve(instr.a)
	if err != nil {
		return 0, err
	}

	var b uint16
	if instr.b != "" {
		b, err = c.resolve(instr.b)
		if err != nil {
			return 0, err
		}
	}

	var value uint16
	switch instr.op {
	case "":
		value = a
	case "NOT":
		value = ^a
	case "AND":
		value = a & b
	case "OR":
		value = a | b
	case "LSHIFT":
		value = a << b
	case "RSHIFT":
		value = a >> b
	}

	c.signals[s] = value
	return value, nil
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	circuit := newCircuit()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		err := circuit.addInstruction(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
	}
	if err = scanner.Err(); err != nil {
		log.Fatal(err)
	}

	p1, err := circuit.resolve("a")
	if err != nil {
		log.Fatal(err)
	}

	clear(circuit.signals)
	circuit.signals["b"] = p1

	p2, err := circuit.resolve("a")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(p1, p2)
}
