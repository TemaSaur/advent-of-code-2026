package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	program := scanner.Text()

	waypoints := "roygbv"
	length := len(waypoints)
	codes := make(map[rune]int)

	for i, c := range waypoints {
		codes[c] = i
	}

	pos := 0

	for _, command := range program {
		if (pos % length) >= codes[command] {
			pos = (pos/length+1)*length + codes[command]
		} else {
			pos = (pos/length)*length + codes[command]
		}
	}

	fmt.Println(pos)
}
