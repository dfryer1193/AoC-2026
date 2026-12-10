// https://adventofcode.com/2026/day/10
package main

import (
	"math"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

type qNode struct {
	p    point
	cost int
	dist int
}

func (n *qNode) totalCost() int {
	return n.cost + n.dist
}

type pQueue[T any] struct {
	q    []T
	less func(a T, b T) bool
}

func (q *pQueue[T]) add(p ...T) {
	for _, p := range p {
		q.q = append(q.q, p)
		q.siftUp()
	}
}

func (q *pQueue[T]) siftUp() {
	if len(q.q) <= 1 {
		return
	}

	idx := len(q.q) - 1
	parent := (idx - 1) / 2
	for q.less(q.q[idx], q.q[parent]) {
		q.swap(idx, parent)
		idx = parent
		parent = (idx - 1) / 2
	}

}

func (q *pQueue[T]) siftDown() {
	if len(q.q) == 0 {
		return
	}

	q.swap(0, len(q.q)-1)
	q.q = q.q[:len(q.q)-1]

	if len(q.q) == 1 {
		return
	}

	for idx := 0; idx < len(q.q); {
		leftIdx := 2*idx + 1
		rightIdx := 2*idx + 2
		hasRight := false

		if leftIdx >= len(q.q) {
			break
		}

		if rightIdx < len(q.q) {
			hasRight = true
		}

		if !hasRight {
			if q.less(q.q[leftIdx], q.q[idx]) {
				q.swap(idx, leftIdx)
				idx = leftIdx
			} else {
				break
			}

			continue
		}

		swapIdx := rightIdx
		if q.less(q.q[leftIdx], q.q[rightIdx]) {
			swapIdx = leftIdx
		}

		if q.less(q.q[swapIdx], q.q[idx]) {
			q.swap(idx, swapIdx)
			idx = swapIdx
		} else {
			break
		}
	}
}

func (q *pQueue[T]) swap(i int, j int) {
	tmp := q.q[i]
	q.q[i] = q.q[j]
	q.q[j] = tmp
}

func (q *pQueue[T]) pop() T {
	if len(q.q) == 0 {
		var zero T
		return zero
	}

	head := q.q[0]
	q.siftDown()
	return head
}

type point struct {
	x int
	y int
}

func (p *point) distanceTo(other point) int {
	return int(math.Abs(float64(p.x)-float64(other.x)) + math.Abs(float64(p.y)-float64(other.y)))
}

type robot struct {
	loc   point
	steps int
}

type lakebed struct {
	grid     [][]rune
	shelters set.Set[point]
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
			p.x+modx[i] >= len(l.grid[0]) ||
			p.y+mody[i] < 0 ||
			p.y+mody[i] >= len(l.grid) {
			continue
		}

		neighbors = append(neighbors, point{x: p.x + modx[i], y: p.y + mody[i]})
	}

	return neighbors
}

func (l *lakebed) solve() int {
	instructionCount := 0
	for _, r := range l.robots {
		for _, s := range l.shelters.Items() {
			steps, reachable := l.getPathToTarget(r, s)
			if !reachable {
				continue
			}

			l.shelters.Remove(s)
			instructionCount += steps
			break
		}
	}

	return instructionCount
}

func (l *lakebed) getPathToTarget(r *robot, t point) (int, bool) {
	frontier := &pQueue[*qNode]{
		less: func(a, b *qNode) bool {
			if a.totalCost() == b.totalCost() {
				return a.cost > b.cost
			}

			return a.totalCost() < b.totalCost()
		},
	}
	stepsToPoint := make(map[point]int)

	stepsToPoint[r.loc] = 0
	frontier.add(&qNode{p: r.loc, cost: 0, dist: r.loc.distanceTo(t)})

	for n := frontier.pop(); n != nil; n = frontier.pop() {
		if n.p == t {
			break
		}

		if n.cost > stepsToPoint[n.p] {
			continue
		}

		neighbors := l.getNeighbors(n.p)
		for _, nxt := range neighbors {
			if l.get(nxt) == '#' {
				continue
			}

			if steps, ok := stepsToPoint[nxt]; ok {
				if n.cost+1 >= steps {
					continue
				}
			}

			stepsToPoint[nxt] = n.cost + 1
			frontier.add(&qNode{p: nxt, cost: n.cost + 1, dist: nxt.distanceTo(t)})
		}
	}

	steps, ok := stepsToPoint[t]
	return steps, ok
}

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	lakebeds := make([]*lakebed, 0)
	cur := &lakebed{shelters: set.New[point]()}
	for _, line := range parse.Lines(input) {
		if len(line) == 0 {
			lakebeds = append(lakebeds, cur)
			cur = &lakebed{shelters: set.New[point]()}
			continue
		}

		y := len(cur.grid)
		cur.grid = append(cur.grid, []rune(line))
		for x, c := range line {
			if c == 'S' {
				cur.shelters.Add(point{x: x, y: y})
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
	lakebeds = append(lakebeds, cur)

	product := 1
	for _, l := range lakebeds {
		product *= l.solve()
	}
	return product
}

func part2(input string) any {
	return nil
}
