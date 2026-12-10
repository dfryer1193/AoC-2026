// https://adventofcode.com/2026/day/10
package main

import (
	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

type queue struct {
	q []point
}

func (q *queue) add(p ...point) {
	q.q = append(q.q, p...)
}

func (q *queue) pop() *point {
	if len(q.q) == 0 {
		return nil
	}

	head := q.q[0]
	q.q = q.q[1:]
	return &head
}

type point struct {
	x int
	y int
}

type robot struct {
	loc   point
	steps int
}

type lakebed struct {
	grid     [][]rune
	shelters []point
	robots   []*robot
}

func (l *lakebed) get(p point) rune {
	return l.grid[p.y][p.x]
}

func (l *lakebed) getNeighbors(p point) []point {
	modx := []int{0, 1, 0, -1}
	mody := []int{-1, 0, 1, 0}
	var neighbors []point

	for i := 0; i < 4; i++ {
		if p.x+modx[i] < 0 ||
			p.x+modx[i] >= len(l.grid[p.y]) ||
			p.y+mody[i] < 0 ||
			p.y+mody[i] >= len(l.grid) {
			continue
		}

		neighbors = append(neighbors, point{x: p.x + modx[i], y: p.y + mody[i]})
	}

	return neighbors
}

func (l *lakebed) getPathToTarget(r *robot, t point) int {
	frontier := &queue{}
	visited := make(map[point]*point)

	visited[r.loc] = nil
	frontier.add(r.loc)

	for n := frontier.pop(); n != nil; n = frontier.pop() {
		neighbors := l.getNeighbors(*n)
	}
}

func (l *lakebed) search(start point, frontier []point, parents map[point]point)

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	lakebeds := make([]*lakebed, 0)
	cur := &lakebed{}
	for y, line := range parse.Lines(input) {
		if len(line) == 0 {
			lakebeds = append(lakebeds, cur)
			cur = &lakebed{}
			continue
		}

		cur.grid = append(cur.grid, []rune(line))
		for x, c := range line {
			if c == 'S' {
				cur.shelters = append(cur.shelters, point{x: x, y: y})
			}

			if c == '@' {
				r := &robot{
					loc: point{
						x: x,
						y: y,
					},
				}
				cur.robots = append(cur.robots, r)
			}
		}
	}
	return nil
}

func part2(input string) any {
	return nil
}
