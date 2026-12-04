package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func countUnique(code string) int {
	seen := make(map[rune]int)

	for _, c := range code {
		if c == '?' {
			continue
		}
		seen[c] = 1
	}

	return len(seen)
}

func solveOne(code string) int {
	unique := countUnique(code)
	if unique < 2 {
		return 1
	}

	for length := unique; length < len(code); length++ {
		pos := slices.Repeat([]rune{'?'}, length)

		ok := true
		for i, c := range code {
			if c == '?' {
				continue
			}
			if pos[i%length] != '?' && pos[i%length] != c {
				ok = false
				break
			}

			pos[i%length] = c
		}

		if ok {
			return length
		}
	}

	return len(code)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	sum := 0
	for scanner.Scan() {
		code := scanner.Text()

		res := solveOne(code)
		sum += res
		fmt.Println(res)
	}
	fmt.Println(sum)
}
