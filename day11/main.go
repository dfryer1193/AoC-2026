// https://adventofcode.com/2026/day/11
package main

import (
	"math"
	"slices"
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

type run struct {
	lo    int64
	hi    int64
	count int64
}

func (r *run) apply(eq *equation) {
	r.lo = eq.eval(r.lo)
	r.hi = eq.eval(r.hi)

	if r.lo > r.hi {
		tmp := r.lo
		r.lo = r.hi
		r.hi = tmp
	}
}

func (r *run) split(eq *equation) (*run, *run) {
	if eq.cond == none {
		return r, nil
	}

	if eq.cond == lessThan {
		if r.lo >= eq.cValue {
			return nil, r
		}
		if r.hi < eq.cValue {
			return r, nil
		}
		return &run{
			lo:    r.lo,
			hi:    eq.cValue - 1,
			count: r.count,
		}, &run{
			lo:    eq.cValue,
			hi:    r.hi,
			count: r.count,
		}
	} else {
		if r.lo > eq.cValue {
			return r, nil
		}
		if r.hi <= eq.cValue {
			return nil, r
		}
		return &run{
			lo:    eq.cValue + 1,
			hi:    r.hi,
			count: r.count,
		}, &run{
			lo:    r.lo,
			hi:    eq.cValue,
			count: r.count,
		}
	}
}

const SENTINEL int64 = math.MaxInt64 / int64(4)

func part2(input string) any {
	var eqs []*equation
	for _, line := range parse.Lines(input) {
		line = strings.TrimSpace(line)
		eq := parseLine(line)
		eqs = append(eqs, eq)
	}

	return getCount(eqs, int64(2026))
}

func getCount(eqs []*equation, target int64) int64 {
	runs := []*run{&run{hi: SENTINEL, lo: -SENTINEL, count: 1}}
	for _, eq := range eqs {
		newRuns := make([]*run, 0)

		for _, r := range runs {
			t, f := r.split(eq)
			if t != nil {
				t.apply(eq)
				newRuns = append(newRuns, t)
			}
			if f != nil {
				newRuns = append(newRuns, f)
			}
		}

		pos2chg := make(map[int64]int)
		for _, r := range newRuns {
			pos2chg[r.lo] += int(r.count)
			pos2chg[r.hi+1] -= int(r.count)
		}
		keys := make([]int64, 0, len(pos2chg))
		for k, _ := range pos2chg {
			keys = append(keys, k)
		}
		slices.Sort(keys)

		total := 0
		mergedRuns := make([]*run, 0, len(newRuns))
		for i, k := range keys {
			total += pos2chg[k]
			if i+1 > len(keys)-1 || total == 0 {
				continue
			}

			mergedRuns = append(mergedRuns, &run{
				lo:    k,
				hi:    keys[i+1] - 1,
				count: int64(total),
			})
		}
		runs = mergedRuns
	}

	value := int64(0)
	for _, r := range runs {
		if r.lo < 2026 || r.hi > 2026 {
			continue
		}

		value = r.count
		break
	}

	return value
}
