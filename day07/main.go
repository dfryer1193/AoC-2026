// https://adventofcode.com/2026/day/7
package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

type equation struct {
	coef  map[string]float64
	konst float64
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	xEq, yEq := parseInstructions(input)
	x, _ := solve(xEq, "SHOVEL")
	y, _ := solve(yEq, "SHOVEL")
	return fmt.Sprintf("%d,%d", x, y)
}

func part2(input string) any {
	xEq, yEq := parseInstructions(input)
	x, _ := solve(xEq, "X")
	y, _ := solve(yEq, "X")
	return fmt.Sprintf("%d,%d", x, y)
}

func parseInstructions(input string) ([]equation, []equation) {
	var xEq []equation
	var yEq []equation
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		parts := strings.SplitN(line, " ", 2)
		id := parts[0]
		instructions := parts[1]

		if strings.HasPrefix(instructions, "is at") { // Direct location
			x, y := parseFixedLocationInstruction(instructions)
			xEq = append(xEq, equation{
				coef:  map[string]float64{id: 1},
				konst: x,
			})
			yEq = append(yEq, equation{
				coef:  map[string]float64{id: 1},
				konst: y,
			})
			continue
		}

		if strings.HasPrefix(instructions, "is between") { // between
			deps := parseBetweenDependencies(instructions)
			xEq = append(xEq, equation{
				coef:  map[string]float64{id: 2, deps[0]: -1, deps[1]: -1},
				konst: 0,
			})
			yEq = append(yEq, equation{
				coef:  map[string]float64{id: 2, deps[0]: -1, deps[1]: -1},
				konst: 0,
			})
			continue
		}

		dep, modX, modY := parseRelativeInstruction(instructions)
		xEq = append(xEq, equation{
			coef:  map[string]float64{id: 1, dep: -1},
			konst: modX,
		})
		yEq = append(yEq, equation{
			coef:  map[string]float64{id: 1, dep: -1},
			konst: modY,
		})
	}

	return xEq, yEq
}

func parseFixedLocationInstruction(instruction string) (float64, float64) {
	trimmed := strings.TrimSpace(instruction)
	coordStr := strings.TrimPrefix(trimmed, "is at ")
	parts := strings.Split(coordStr, ",")
	x, _ := strconv.ParseFloat(parts[0], 64)
	y, _ := strconv.ParseFloat(parts[1], 64)

	return x, y
}

func parseBetweenDependencies(instruction string) []string {
	trimmed := strings.TrimSpace(instruction)
	depStr := strings.TrimPrefix(trimmed, "is between ")
	parts := strings.Split(depStr, " and ")
	return parts
}

func parseRelativeInstruction(instruction string) (string, float64, float64) {
	trimmed := strings.TrimSpace(instruction)
	iStr := strings.TrimPrefix(trimmed, "is ")
	parts := strings.Split(iStr, " from ")
	coordParts := strings.Split(parts[0], ",")
	modX, _ := strconv.ParseFloat(coordParts[0], 64)
	modY, _ := strconv.ParseFloat(coordParts[1], 64)

	return parts[1], modX, modY
}

func solve(eqs []equation, target string) (int, bool) {
	solved := make(map[string]equation)
	for _, eq := range eqs {
		for node := range eq.coef {
			if saved, ok := solved[node]; ok {
				eq = combine(eq, node, saved)
			}
		}

		for k := range eq.coef { // Pick the first remaining node
			for j, saved := range solved {
				if _, ok := saved.coef[k]; ok {
					solved[j] = combine(saved, k, eq)
				}
			}
			solved[k] = eq
			break
		}
	}

	scaled, ok := solved[target]
	if !ok {
		fmt.Println(solved)
		return 0, false
	}

	coef, ok := scaled.coef[target]
	if len(scaled.coef) != 1 || !ok {
		fmt.Println(scaled.coef)
		return 0, false
	}

	ans := scaled.konst / coef
	return int(ans), true
}

func combine(eq equation, solvedKey string, solved equation) equation {
	scaledEq := mult(eq, solved.coef[solvedKey])
	scaledSolved := mult(solved, -1*eq.coef[solvedKey])

	added := add(scaledEq, scaledSolved)
	return mult(added, 1.0/solved.coef[solvedKey])
}

func mult(eq equation, scalar float64) equation {
	newEq := equation{coef: make(map[string]float64)}
	for k, v := range eq.coef {
		newEq.coef[k] = v * scalar
	}
	newEq.konst = eq.konst * scalar

	return newEq
}

func add(eq1 equation, eq2 equation) equation {
	newEq := equation{coef: make(map[string]float64)}
	visited := set.New[string]()
	for k, v := range eq1.coef {
		visited.Add(k)
		v2 := eq2.coef[k]

		if v+v2 == 0 {
			continue
		}

		newEq.coef[k] = v + v2
	}
	for k, v := range eq2.coef {
		if visited.Contains(k) {
			continue
		}

		newEq.coef[k] = v
	}
	newEq.konst = eq1.konst + eq2.konst

	return newEq
}
