package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	R int
	C int
}

func getSquare(r, c, right, down int) []Point {
	return []Point{
		{r, c},
		{r + down, c + right},
		{r + right + down, c + right - down},
		{r + right, c - down},
	}
}

func checkAt(n, r, c int) bool {
	return r >= 0 && r < n && c >= 0 && c < n
}

func checkSquare(n, r, c, right, down int) bool {
	done := make(chan struct{})
	defer close(done)

	for _, p := range getSquare(r, c, right, down) {
		if !checkAt(n, p.R, p.C) {
			return false
		}
	}
	return true
}

func displaySquare(n, r, c, right, down int) {
	for y := range n {
		for x := range n {

			ok := false
			for _, p := range getSquare(r, c, right, down) {
				if y == p.R && x == p.C {
					ok = true
					break
				}
			}
			if ok {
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

			for right := range min(n-r-1, n-c-1) {
				right++
				for down := range min(n, n) {
					if !checkSquare(n, r, c, right, down) {
						break
					}

					ok := true
					for _, p := range getSquare(r, c, right, down) {
						if mp[p.R][p.C] != '#' {
							ok = false
							break
						}
					}
					if ok {
						count++
						// displaySquare(n, r, c, right, down)
					}

				}
			}
		}
	}

	fmt.Println(count)
}
