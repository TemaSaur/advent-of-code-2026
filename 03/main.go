package main

import (
	"bufio"
	"fmt"
	"os"
)

func displaySquare(n, r, c, l int) {
	for y := range n {
		for x := range n {
			if (y == r || y == r+l) && (x == c || x == c+l) {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	mp := make([]string, 0, 5)

	for scanner.Scan() {
		mp = append(mp, scanner.Text())
	}

	if len(mp) != len(mp[0]) {
		fmt.Println("vorp")
		os.Exit(1)
	}

	n := len(mp)
	count := 0

	for r := range n - 1 {
		for c := range n - 1 {
			for l := range min(n-r-1, n-c-1) {
				l++

				if mp[r][c] == '#' && mp[r][c+l] == '#' && mp[r+l][c] == '#' && mp[r+l][c+l] == '#' {
					count++

					// displaySquare(n, r, c, l)
				}
			}
		}
	}

	fmt.Println(count)
}
