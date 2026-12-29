package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Reindeer struct {
	speed    int
	flyTime  int
	restTime int
}

func (r Reindeer) distanceAt(seconds int) int {
	cycle := r.flyTime + r.restTime
	cycles := seconds / cycle
	remainder := seconds % cycle

	flyingSeconds := cycles*r.flyTime + min(remainder, r.flyTime)

	return flyingSeconds * r.speed
}

func race(reindeer []Reindeer, seconds int) (int, int) {
	distances := make([]int, len(reindeer))
	points := make([]int, len(reindeer))

	var bestDistance, bestPoints int

	for t := 1; t <= seconds; t++ {
		for i, r := range reindeer {
			distances[i] = r.distanceAt(t)
			bestDistance = max(bestDistance, distances[i])
		}

		for i, distance := range distances {
			if distance == bestDistance {
				points[i]++
				bestPoints = max(bestPoints, points[i])
			}
		}
	}

	return bestDistance, bestPoints
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	const raceDuration = 2503
	var reindeer []Reindeer

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var name string
		var r Reindeer

		_, err := fmt.Sscanf(scanner.Text(), "%s can fly %d km/s for %d seconds, but then must rest for %d seconds.", &name, &r.speed, &r.flyTime, &r.restTime)
		if err != nil {
			log.Fatal(err)
		}

		reindeer = append(reindeer, r)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	p1, p2 := race(reindeer, raceDuration)

	fmt.Println(p1, p2)
}
