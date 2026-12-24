package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func wrappingPaper(l, w, h int) int {
	lw := l * w
	wh := w * h
	lh := l * h

	return 2*(lw+wh+lh) + min(lw, wh, lh)
}

func ribbon(l, w, h int) int {
	lw := 2 * (l + w)
	wh := 2 * (w + h)
	lh := 2 * (l + h)

	return min(lw, wh, lh) + (l * w * h)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var wrappingPaperResult, ribbonResult int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var l, w, h int
		_, err := fmt.Sscanf(scanner.Text(), "%dx%dx%d", &l, &w, &h)
		if err != nil {
			log.Fatal(err)
		}

		wrappingPaperResult += wrappingPaper(l, w, h)
		ribbonResult += ribbon(l, w, h)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	fmt.Println(wrappingPaperResult, ribbonResult)
}
