// https://adventofcode.com/2026/day/10
package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

type groupState []point

func (state groupState) key() string {
	keyBuilder := strings.Builder{}
	for _, loc := range state {
		fmt.Fprintf(&keyBuilder, "[%d,%d]", loc.x, loc.y)
	}
	return keyBuilder.String()
}

type groupNode struct {
	state     groupState
	cost      int
	heuristic int
}

func (node *groupNode) totalCost() int {
	return node.cost + node.heuristic
}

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

var directions = []point{{x: 0, y: -1}, {x: 1, y: 0}, {x: 0, y: 1}, {x: -1, y: 0}}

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

func (lake *lakebed) inBounds(loc point) bool {
	return loc.x >= 0 && loc.x < len(lake.grid[0]) && loc.y >= 0 && loc.y < len(lake.grid)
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

func (lake *lakebed) applyInstruction(state groupState, direction point) groupState {
	moved := make(groupState, len(state))
	for idx, loc := range state {
		next := point{x: loc.x + direction.x, y: loc.y + direction.y}
		if !lake.inBounds(next) || lake.get(next) == '#' {
			next = loc
		}

		moved[idx] = next
	}

	return moved
}

func (lake *lakebed) allSheltered(state groupState) bool {
	occupied := set.New[point]()
	for _, loc := range state {
		if lake.get(loc) != 'S' || occupied.Contains(loc) {
			return false
		}

		occupied.Add(loc)
	}

	return true
}

func (lake *lakebed) distanceToNearestShelter() map[point]int {
	shelterDistance := make(map[point]int)
	var queue []point
	for _, shelter := range lake.shelters.Items() {
		shelterDistance[shelter] = 0
		queue = append(queue, shelter)
	}

	for len(queue) > 0 {
		loc := queue[0]
		queue = queue[1:]

		for _, next := range lake.getNeighbors(loc) {
			if lake.get(next) == '#' {
				continue
			}

			if _, seen := shelterDistance[next]; seen {
				continue
			}

			shelterDistance[next] = shelterDistance[loc] + 1
			queue = append(queue, next)
		}
	}

	return shelterDistance
}

func (lake *lakebed) estimate(state groupState, shelterDistance map[point]int) (int, bool) {
	furthest := 0
	for _, loc := range state {
		distance, ok := shelterDistance[loc]
		if !ok {
			return 0, false
		}

		furthest = max(furthest, distance)
	}

	return furthest, true
}

func (lake *lakebed) solve2() int {
	shelterDistance := lake.distanceToNearestShelter()

	start := make(groupState, len(lake.robots))
	for idx, bot := range lake.robots {
		start[idx] = bot.loc
	}

	frontier := &pQueue[*groupNode]{
		less: func(first, second *groupNode) bool {
			if first.totalCost() == second.totalCost() {
				return first.cost > second.cost
			}

			return first.totalCost() < second.totalCost()
		},
	}
	costToState := make(map[string]int)

	costToState[start.key()] = 0
	startEstimate, _ := lake.estimate(start, shelterDistance)
	frontier.add(&groupNode{state: start, cost: 0, heuristic: startEstimate})

	for node := frontier.pop(); node != nil; node = frontier.pop() {
		if lake.allSheltered(node.state) {
			return node.cost
		}

		if node.cost > costToState[node.state.key()] {
			continue
		}

		for _, direction := range directions {
			next := lake.applyInstruction(node.state, direction)
			nextEstimate, alive := lake.estimate(next, shelterDistance)
			if !alive {
				continue
			}

			if cost, ok := costToState[next.key()]; ok {
				if node.cost+1 >= cost {
					continue
				}
			}

			costToState[next.key()] = node.cost + 1
			frontier.add(&groupNode{state: next, cost: node.cost + 1, heuristic: nextEstimate})
		}
	}

	return -1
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
	lakebeds := make([]*lakebed, 0)
	cur := &lakebed{shelters: set.New[point]()}
	for _, line := range parse.Lines(input) {
		if len(line) == 0 {
			lakebeds = append(lakebeds, cur)
			cur = &lakebed{shelters: set.New[point]()}
			continue
		}

		row := len(cur.grid)
		cur.grid = append(cur.grid, []rune(line))
		for column, cell := range line {
			if cell == 'S' {
				cur.shelters.Add(point{x: column, y: row})
			}

			if cell == '@' {
				bot := &robot{
					loc: point{
						x: column,
						y: row,
					},
				}
				cur.robots = append(cur.robots, bot)
			}
		}
	}
	lakebeds = append(lakebeds, cur)

	product := 1
	for _, lake := range lakebeds {
		product *= lake.solve2()
	}
	return product
}
