package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"math"
	"strings"
)

func secretNumber(secretKey string, leadingZeros int) int {
	prefix := strings.Repeat("0", leadingZeros)

	for result := range math.MaxInt {
		key := fmt.Sprintf("%s%d", secretKey, result)
		hash := md5.Sum([]byte(key))
		hexa := hex.EncodeToString(hash[:])

		if strings.HasPrefix(hexa, prefix) {
			return result
		}
	}

	return 0
}

func main() {
	const secretKey = "bgvyzdsv"

	p1 := secretNumber(secretKey, 5)
	fmt.Println(p1)

	p2 := secretNumber(secretKey, 6)
	fmt.Println(p2)
}
