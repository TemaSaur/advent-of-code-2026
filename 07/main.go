package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Point struct {
	x int
	y int
}

type Dependency struct {
	from     string
	betweenA string
	betweenB string
	d        Point
}

func getSignedInt(n int, sign rune) int {
	if sign == '-' {
		return -n
	}
	return n
}

func between(a, b Point) Point {
	return Point{
		(a.x + b.x) / 2,
		(a.y + b.y) / 2,
	}
}

func routeCase(line string, state map[string]Point, depends map[string]Dependency) {
	var name string

	if strings.Contains(line, "at") {
		p := Point{}

		fmt.Sscanf(line, "%s is at %d,%d", &name, &p.x, &p.y)
		state[name] = p
	} else if strings.Contains(line, "from") {
		d := Point{}
		var from string
		var xsign, ysign rune

		fmt.Sscanf(line, "%s is %c%d,%c%d from %s", &name, &xsign, &d.x, &ysign, &d.y, &from)
		d.x = getSignedInt(d.x, xsign)
		d.y = getSignedInt(d.y, ysign)
		depends[name] = Dependency{from: from, d: d}
	} else {
		var betweenA, betweenB string

		fmt.Sscanf(line, "%s is between %s and %s", &name, &betweenA, &betweenB)
		depends[name] = Dependency{betweenA: betweenA, betweenB: betweenB}
	}
}

func solve(name string, state map[string]Point, dependencies map[string]Dependency) Point {
	defer delete(dependencies, name)

	depends, ok := dependencies[name]
	if !ok {
		return state[name]
	}

	if depends.betweenA == "" {
		p := solve(depends.from, state, dependencies)
		state[name] = Point{p.x + depends.d.x, p.y + depends.d.y}
	} else {
		pA := solve(depends.betweenA, state, dependencies)
		pB := solve(depends.betweenB, state, dependencies)
		state[name] = between(pA, pB)
	}

	return state[name]
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	state := make(map[string]Point)
	depends := make(map[string]Dependency)

	for scanner.Scan() {
		line := scanner.Text()
		routeCase(line, state, depends)
	}

	fmt.Println(state)
	fmt.Println(depends)

	fmt.Println(solve("SHOVEL", state, depends))

}
