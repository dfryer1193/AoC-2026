// https://adventofcode.com/2026/day/7
package main

import (
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/runner"
)

func main() {
	runner.Main(part1, part2)
}

type location struct {
	x          int
	y          int
	hasCoords  bool
	dependents []*location
}

func (l *location) setLocation(x int, y int) {
	l.x = x
	l.y = y
	l.hasCoords = true
}

func (l *location) addDependents(deps ...*location) {
	if l.dependents == nil {
		l.dependents = make([]*location, 0, len(deps))
	}

	l.dependents = append(l.dependents, deps...)
}

func (l *location) isSet() bool {
	return l.hasCoords
}

func part1(input string) any {
	instructionMap := make(map[string]string)
	dependencyMap := make(map[string][]string)
	locationMap := make(map[string]*location)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		parts := strings.SplitN(line, " ", 1)
		id := parts[0]
		instructions := parts[1]
		instructionMap[id] = instructions

		if strings.HasPrefix(instructions, "is at") { // Direct location
			if _, ok := locationMap[id]; !ok {
				locationMap[id] = &location{}
			}

			x, y := parseFixedLocationInstruction(instructions)
			locationMap[id].setLocation(x, y)
		}
	}
	return nil
}

func part2(input string) any {
	return nil
}
