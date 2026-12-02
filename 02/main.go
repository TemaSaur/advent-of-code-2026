package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func execute(program string, length int, codes map[rune]int, pos *int) {
	for _, command := range program {
		if (*pos % length) >= codes[command] {
			*pos = (*pos/length+1)*length + codes[command]
		} else {
			*pos = (*pos/length)*length + codes[command]
		}
	}
}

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
	execute(program, length, codes, &pos)

	fmt.Println(pos)

	// part 2, rearrange

	counts := make(map[rune]int)

	for _, c := range program {
		counts[c]++
	}

	newOrder := "rvbgyo"
	newProgramSB := strings.Builder{}

	for _, c := range newOrder {
		newProgramSB.WriteString(strings.Repeat(string(c), counts[c]))
	}

	newProgram := newProgramSB.String()

	fmt.Println(newProgram)

	pos = 0
	execute(newProgram, length, codes, &pos)

	fmt.Println(pos)
}
