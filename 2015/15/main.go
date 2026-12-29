package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Properties struct {
	capacity   int
	durability int
	flavor     int
	texture    int
	calories   int
}

func (p Properties) add(ingredient Properties, qty int) Properties {
	p.capacity += ingredient.capacity * qty
	p.durability += ingredient.durability * qty
	p.flavor += ingredient.flavor * qty
	p.texture += ingredient.texture * qty
	p.calories += ingredient.calories * qty

	return p
}

func (p Properties) score() int {
	return max(0, p.capacity) * max(0, p.durability) * max(0, p.flavor) * max(0, p.texture)
}

func highestScore(ingredients []Properties, teaspoons, targetCalories int) (int, int) {
	var p1, p2 int

	var dfs func(int, int, Properties)
	dfs = func(index int, remaining int, totals Properties) {
		ingredient := ingredients[index]

		if index == len(ingredients)-1 {
			totals = totals.add(ingredient, remaining)
			score := totals.score()

			p1 = max(p1, score)

			if totals.calories == targetCalories {
				p2 = max(p2, score)
			}

			return
		}

		for qty := range remaining + 1 {
			next := totals.add(ingredient, qty)
			dfs(index+1, remaining-qty, next)
		}
	}

	dfs(0, teaspoons, Properties{})

	return p1, p2
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var ingredients []Properties

	scanner := bufio.NewScanner(file)
	var name string
	var ingredient Properties

	for scanner.Scan() {
		_, err := fmt.Sscanf(scanner.Text(), "%s capacity %d, durability %d, flavor %d, texture %d, calories %d", &name, &ingredient.capacity, &ingredient.durability, &ingredient.flavor, &ingredient.texture, &ingredient.calories)
		if err != nil {
			log.Fatal(err)
		}

		name = strings.TrimSuffix(name, ":")

		ingredients = append(ingredients, ingredient)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	const teaspoons = 100
	const targetCalories = 500
	p1, p2 := highestScore(ingredients, teaspoons, targetCalories)

	fmt.Println(p1, p2)
}
