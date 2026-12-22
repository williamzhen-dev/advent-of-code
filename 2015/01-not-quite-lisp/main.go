package main

import (
	"fmt"
	"os"
)

func main() {
	var data, err = os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	var floor int16 = 0
	var basementPosition int = 0

	for i := range data {
		var char string = string(data[i])
		if char == "(" {
			floor++
		} else {
			floor--
		}

		if basementPosition == 0 && floor == -1 {
			basementPosition = i + 1
		}
	}

	fmt.Println(floor, basementPosition)
}
