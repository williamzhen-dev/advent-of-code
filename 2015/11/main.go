package main

import (
	"bytes"
	"fmt"
)

func hasIncreasingStraight(p []byte) bool {
	for i := 0; i < len(p)-2; i++ {
		if p[i+2]-p[i+1] == 1 && p[i+1]-p[i] == 1 {
			return true
		}
	}

	return false
}

func hasPairs(p []byte) bool {
	var first byte

	for i := 0; i < len(p)-1; i++ {
		if p[i] != p[i+1] {
			continue
		}

		if first != 0 && first != p[i] {
			return true
		}

		first = p[i]
		i++
	}

	return false
}

func increment(p []byte) bool {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] < 'z' {
			p[i]++
			return true
		}
		p[i] = 'a'
	}

	return false
}

func nextPassword(s string) string {
	p := []byte(s)
	for increment(p) {
		if i := bytes.IndexAny(p, "iol"); i != -1 {
			p[i]++

			for j := i + 1; j < len(p); j++ {
				p[j] = 'a'
			}
		}

		if hasIncreasingStraight(p) && hasPairs(p) {
			return string(p)
		}
	}

	return ""
}

func main() {
	const input = "hepxcrrq"

	p1 := nextPassword(input)
	p2 := nextPassword(p1)

	fmt.Println(p1, p2)
}
