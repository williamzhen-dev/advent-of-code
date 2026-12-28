package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func sumNumbers(value any) (float64, float64) {
	var p1, p2 float64

	switch v := value.(type) {
	case float64:
		return v, v
	case []any:
		for _, item := range v {
			i, j := sumNumbers(item)
			p1 += i
			p2 += j
		}
	case map[string]any:
		hasRed := false

		for _, item := range v {
			if item == "red" {
				hasRed = true
			}

			i, j := sumNumbers(item)
			p1 += i
			p2 += j
		}

		if hasRed {
			p2 = 0
		}
	}

	return p1, p2
}

func main() {
	data, err := os.ReadFile("input.json")
	if err != nil {
		log.Fatal(err)
	}

	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		log.Fatal(err)
	}

	p1, p2 := sumNumbers(value)

	fmt.Println(p1, p2)
}
