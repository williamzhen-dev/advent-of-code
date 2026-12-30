package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

var reference = map[string]int{}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var aunts [500]map[string]int
	var realSue = map[string]int{
		"children":    3,
		"cats":        7,
		"samoyeds":    2,
		"pomeranians": 3,
		"akitas":      0,
		"vizslas":     0,
		"goldfish":    5,
		"trees":       3,
		"cars":        2,
		"perfumes":    1,
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		name, aunt, found := strings.Cut(scanner.Text(), ": ")
		if !found {
			log.Fatal("Invalid aunt")
		}

		id, err := strconv.Atoi(strings.TrimPrefix(name, "Sue "))
		if err != nil {
			log.Fatal(err)
		}

		aunts[id-1] = make(map[string]int)

		for field := range strings.SplitSeq(aunt, ", ") {
			key, val, _ := strings.Cut(field, ": ")
			value, err := strconv.Atoi(val)
			if err != nil {
				log.Fatal(err)
			}

			aunts[id-1][key] = value
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	var p1, p2 int
	for i, aunt := range aunts {
		p1Valid, p2Valid := true, true

		for key, value := range aunt {
			realValue, ok := realSue[key]
			if ok {
				if value != realValue {
					p1Valid = false
				}

				switch key {
				case "cats", "trees":
					if value <= realValue {
						p2Valid = false
					}
				case "pomeranians", "goldfish":
					if value >= realValue {
						p2Valid = false
					}
				default:
					if value != realValue {
						p2Valid = false
					}
				}
			}
		}

		if p1Valid {
			p1 = i + 1
		}
		if p2Valid {
			p2 = i + 1
		}
	}

	fmt.Println(p1, p2)
}
