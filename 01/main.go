package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	counter := make(map[int]int)

	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			break
		}

		counter[id]++
	}

	res := make([][]int, 0, 6)
	for k, v := range counter {
		res = append(res, []int{k, v})
	}

	slices.SortFunc(res, func(a, b []int) int {
		return b[1] - a[1]
	})
	a := res[0][0]
	b := res[1][0]
	c := res[2][0]

	fmt.Println(a, b, c)
	fmt.Println(a * b * c)

	slices.SortFunc(res, func(a, b []int) int {
		return a[1] - b[1]
	})
	a = res[0][0]
	b = res[1][0]
	c = res[2][0]

	fmt.Println(a, b, c)
	fmt.Println(a * b * c)
}
