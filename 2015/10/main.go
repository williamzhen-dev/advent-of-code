package main

import (
	"fmt"
	"strconv"
	"strings"
)

func lookAndSay(s string) string {
	var result strings.Builder

	var l int
	for r := 0; r < len(s); {
		for r < len(s) && s[l] == s[r] {
			r++
		}

		result.WriteString(strconv.Itoa(r - l))
		result.WriteByte(s[l])

		l = r
	}

	return result.String()
}

func main() {
	var input string = "1321131112"

	for range 40 {
		input = lookAndSay(input)
	}
	p1 := len(input)

	for range 10 {
		input = lookAndSay(input)
	}
	p2 := len(input)

	fmt.Println(p1, p2)
}
