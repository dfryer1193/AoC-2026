// https://adventofcode.com/2026/day/11
package main

import (
	"strconv"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

type operand int

const (
	minus operand = iota
	plus
)

type condition int

const (
	none condition = iota
	greaterThan
	lessThan
)

type equation struct {
	position int
	value    int64
	op       operand
	cond     condition
	cValue   int64
}

func (e *equation) eval(acc int64) int64 {
	if e.cond == greaterThan && acc <= e.cValue {
		return acc
	}

	if e.cond == lessThan && acc >= e.cValue {
		return acc
	}

	if e.op == minus {
		if e.position == 0 {
			return e.value - acc
		} else if e.position == 1 {
			return acc - e.value
		}
	}

	return e.value + acc
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	acc := int64(2026)
	for _, line := range parse.Lines(input) {
		line = strings.TrimSpace(line)
		eq := parseLine(line)
		acc = eq.eval(acc)
	}
	return acc
}

func parseLine(input string) *equation {
	out := &equation{}
	noPfx := strings.TrimPrefix(input, "acc = ")
	parts := strings.Split(noPfx, " if ")
	hasCondition := false
	if len(parts) == 2 {
		hasCondition = true
	}

	if hasCondition {
		if strings.Contains(parts[1], "<") {
			out.cond = lessThan
			cParts := strings.Split(parts[1], " < ")
			out.cValue, _ = strconv.ParseInt(cParts[1], 10, 64)
		} else {
			out.cond = greaterThan
			cParts := strings.Split(parts[1], " > ")
			out.cValue, _ = strconv.ParseInt(cParts[1], 10, 64)
		}
	}

	var eqParts []string
	if strings.Contains(parts[0], "+") {
		out.op = plus
		eqParts = strings.Split(parts[0], " + ")
	} else {
		eqParts = strings.Split(parts[0], " - ")
	}

	if eqParts[0] == "acc" {
		out.position = 1
		out.value, _ = strconv.ParseInt(eqParts[1], 10, 64)
	} else {
		out.value, _ = strconv.ParseInt(eqParts[0], 10, 64)
	}

	return out
}

func part2(input string) any {
	return nil
}
