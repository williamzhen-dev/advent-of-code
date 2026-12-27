package main

import (
	"fmt"
)

func hasIncreasingStraight(s string) bool {
	for i := 0; i < len(s)-2; i++ {
		if s[i+2]-s[i+1] == 1 && s[i+1]-s[i] == 1 {
			return true
		}
	}
	return false
}

func hasPairs(s string) bool {
	pairs := make(map[string]int)

	for i := 0; i < len(s)-1; i++ {
		if s[i] == s[i+1] {
			pair := s[i : i+1]
			pairs[pair] = i
		}
	}

	return len(pairs) >= 2
}

func hasConfusingChar(s string) bool {
	for _, char := range s {
		if char == 'i' || char == 'o' || char == 'l' {
			return true
		}
	}
	return false
}

func increment(s string) string {
	b := []byte(s)

	for i := len(b) - 1; i >= 0; i-- {
		if b[i] < 'z' {
			b[i]++
			return string(b)
		}
		b[i] = 'a'
	}

	return string(b)
}

func main() {
	var input string = "hepxcrrq"
	// var input string = "abcdefgh"

	p1 := input
	for input != "zzzzzzzz" {
		p1 = increment(p1)

		if !hasConfusingChar(p1) && hasIncreasingStraight(p1) && hasPairs(p1) {
			break
		}
	}

	p2 := p1
	for input != "zzzzzzzz" {
		p2 = increment(p2)

		if !hasConfusingChar(p2) && hasIncreasingStraight(p2) && hasPairs(p2) {
			break
		}
	}

	fmt.Println(p1, p2)
}
