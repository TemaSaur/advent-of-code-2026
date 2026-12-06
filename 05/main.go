package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

func oct(x int) int {
	digits := []int{}
	for x > 0 {
		digits = append(digits, x%8)
		x /= 8
	}
	for _, digit := range slices.Backward(digits) {
		x = x*10 + digit
	}
	return x
}

func getReplace(a, b int) func(int) int {
	return func(x int) int {
		if x == 0 {
			return b
		}
		digits := []int{}
		for x > 0 {
			digits = append(digits, x%10)
			x /= 10
		}
		for _, digit := range slices.Backward(digits) {
			if digit == a {
				digit = b
			}
			x = x*10 + digit
		}
		return x
	}
}

func getTokenFunc(token string) func(int) int {
	if len(token) == 3 {
		a := int(token[1] - '0')

		return func(x int) int {
			return x*10 + a
		}
	}

	if token[1] == '*' {
		a := int(token[2] - '0')
		return func(x int) int {
			return x * a
		}
	}

	if token[1] == '/' {
		a := int(token[2] - '0')
		return func(x int) int {
			return x / a
		}
	}

	if strings.Contains(token, "->") {
		a := int(token[1] - '0')
		b := int(token[4] - '0')
		return getReplace(a, b)
	}

	if token == "[oct]" {
		return oct
	}

	if token == "[bksp]" {
		return func(x int) int {
			return x / 10
		}
	}

	_ = fmt.Errorf("vorp")
	return func(x int) int { return x }
}

func apply(x int, funs []func(int) int, set map[int]int, steps int) {
	if steps == 0 {
		return
	}
	for _, fun := range funs {
		res := fun(x)
		if res >= 10000 {
			continue
		}
		_, ok := set[res]
		if ok {
			continue
		}
		set[res] = res
		apply(res, funs, set, steps-1)
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input := scanner.Text()

	funs := []func(int) int{}

	for token := range strings.SplitSeq(input, " ") {
		funs = append(funs, getTokenFunc(token))
	}

	set := map[int]int{}

	apply(0, funs, set, 10000000)

	values := slices.Sorted(maps.Keys(set))

	sum := 0
	for _, x := range values {
		fmt.Println(x)
		sum += x
	}
	fmt.Println(sum)
}
