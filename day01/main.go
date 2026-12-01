// https://adventofcode.com/2026/day/1
package main

import (
	"slices"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

type idWithCount struct {
	Id    int
	Count int
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	vals := parse.IntList(input)
	idCounts := make(map[int]int)

	for _, val := range vals {
		idCounts[val]++
	}

	idsWithCounts := make([]idWithCount, 0)
	for id, count := range idCounts {
		idsWithCounts = append(idsWithCounts, idWithCount{Id: id, Count: count})
	}

	slices.SortFunc(idsWithCounts, func(a, b idWithCount) int {
		return b.Count - a.Count
	})

	return idsWithCounts[0].Id * idsWithCounts[1].Id * idsWithCounts[2].Id
}

func part2(input string) any {
	vals := parse.IntList(input)
	idCounts := make(map[int]int)

	for _, val := range vals {
		idCounts[val]++
	}

	idsWithCounts := make([]idWithCount, 0)
	for id, count := range idCounts {
		idsWithCounts = append(idsWithCounts, idWithCount{Id: id, Count: count})
	}

	slices.SortFunc(idsWithCounts, func(a, b idWithCount) int {
		return a.Count - b.Count
	})

	return idsWithCounts[0].Id * idsWithCounts[1].Id * idsWithCounts[2].Id
}
