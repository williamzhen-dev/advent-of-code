package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var totalCodeChars, totalEncodeChars, totalValueChars int

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		totalCodeChars += len(line)

		s := strconv.Quote(line)
		totalEncodeChars += len(s)

		s, err := strconv.Unquote(line)
		if err != nil {
			log.Fatal(err)
		}
		totalValueChars += len(s)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	p1 := totalCodeChars - totalValueChars
	p2 := totalEncodeChars - totalCodeChars

	fmt.Println(p1, p2)
}
