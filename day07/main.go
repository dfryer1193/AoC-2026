// https://adventofcode.com/2026/day/7
package main

import (
	"strconv"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/runner"
)

type operation int

const (
	none operation = iota
	relative
	between
	end
)

type depNode struct {
	id   string
	op   operation
	modX int
	modY int
	deps []string
}

func main() {
	runner.Main(part1, part2)
}

type location struct {
	x int
	y int
}

func (l *location) String() string {
	return strconv.Itoa(l.x) + "," + strconv.Itoa(l.y)
}

func part1(input string) any {
	depNodes, locations := parseInstructions(input)
	return findLocation(depNodes, locations, "SHOVEL")
}

func part2(input string) any {
	depNodes, locations := parseInstructions(input)
	return findLocation(depNodes, locations, "X")
}

func parseInstructions(input string) (map[string]*depNode, map[string]*location) {
	depNodes := make(map[string][]*depNode)
	locations := make(map[string]*location)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		parts := strings.SplitN(line, " ", 2)
		id := parts[0]
		instructions := parts[1]
		dn := &depNode{id: id}

		if strings.HasPrefix(instructions, "is at") { // Direct location
			x, y := parseFixedLocationInstruction(instructions)
			locations[id] = &location{
				x: x,
				y: y,
			}
			depNodes[id] = append(depNodes[id], dn)
			continue
		}

		if strings.HasPrefix(instructions, "is between") { // between
			op := between
			deps := parseBetweenDependencies(instructions)
			dn.op = op
			dn.deps = deps
			depNodes[deps[0]] = &depNode{
				id:   deps[0],
				op:   end,
				deps: []string{id, deps[1]},
			}
			continue
		}

		op := relative
		dep, modX, modY := parseRelativeInstruction(instructions)
		depNodes[id].op = op
		depNodes[id].deps = []string{dep}
		depNodes[id].modX = modX
		depNodes[id].modY = modY
	}

	return depNodes, locations
}

func parseFixedLocationInstruction(instruction string) (int, int) {
	trimmed := strings.TrimSpace(instruction)
	coordStr := strings.TrimPrefix(trimmed, "is at ")
	parts := strings.Split(coordStr, ",")
	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])

	return x, y
}

func parseBetweenDependencies(instruction string) []string {
	trimmed := strings.TrimSpace(instruction)
	depStr := strings.TrimPrefix(trimmed, "is between ")
	parts := strings.Split(depStr, " and ")
	return parts
}

func parseRelativeInstruction(instruction string) (string, int, int) {
	trimmed := strings.TrimSpace(instruction)
	iStr := strings.TrimPrefix(trimmed, "is ")
	parts := strings.Split(iStr, " from ")
	coordParts := strings.Split(parts[0], ",")
	modX, _ := strconv.Atoi(coordParts[0])
	modY, _ := strconv.Atoi(coordParts[1])

	return parts[1], modX, modY
}

func findLocation(nodes map[string]*depNode, locations map[string]*location, id string) *location {
	node := nodes[id]
	if node.op == none {
		return locations[id]
	}

	if loc, ok := locations[id]; ok {
		return loc
	}

	if node.op == relative {
		dep := findLocation(nodes, locations, node.deps[0])
		locations[id] = &location{
			x: dep.x + node.modX,
			y: dep.y + node.modY,
		}

		return locations[id]
	}

	l1 := findLocation(nodes, locations, node.deps[0])
	l2 := findLocation(nodes, locations, node.deps[1])

	locations[id] = &location{
		x: (l1.x + l2.x) / 2,
		y: (l1.y + l2.y) / 2,
	}

	return locations[id]
}
