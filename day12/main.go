// https://adventofcode.com/2026/day/12
package main

import (
	"container/heap"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/parse"
	"github.com/dfryer1193/AoC-2026/internal/runner"
)

type point struct {
	x int
	y int
}

func (p point) add(p2 point) point {
	return point{
		x: p.x + p2.x,
		y: p.y + p2.y,
	}
}

type distKey struct {
	roomType rune
	entry    direction
	exit     direction
}

type grid [][]rune

func (g grid) get(x int, y int) rune {
	return g[y][x]
}

func (g grid) getPt(p point) rune {
	return g[p.y][p.x]
}

func (g grid) isValid(p point) bool {
	return p.x >= 0 && p.y >= 0 && p.x < len(g[0]) && p.y < len(g)
}

func main() {
	runner.Main(part1, part2)
}

type direction int

const (
	U direction = iota
	D
	L
	R
)

var directions = []direction{U, D, L, R}

func (d direction) opposite() direction {
	switch d {
	case U:
		return D
	case D:
		return U
	case L:
		return R
	}
	return L
}

// doorPoint is the cell of the door on side d of an n×n room.
func doorPoint(d direction, n int) point {
	mid, last := n/2, n-1
	switch d {
	case U:
		return point{x: mid, y: 0}
	case D:
		return point{x: mid, y: last}
	case L:
		return point{x: 0, y: mid}
	}
	return point{x: last, y: mid}
}

var dir2mod map[direction]point = map[direction]point{
	U: point{y: -1},
	D: point{y: 1},
	L: point{x: -1},
	R: point{x: 1},
}

const (
	topType    = 'T'
	expansions = 8
)

func part1(input string) any {
	return newSolver(input).solve(expansions)
}

func part2(input string) any {
	return nil
}

type parseState string

const (
	none       parseState = ""
	roomHeader parseState = "room_type"
	roomComp   parseState = "room_composition"
	roomShape  parseState = "room_shape"
)

func (ps parseState) nextState() parseState {
	if ps == roomHeader {
		return roomComp
	}

	if ps == roomComp {
		return roomShape
	}

	return none
}

func parseRooms(input string) (map[rune]grid, map[rune]grid) {
	t2s := make(map[rune]grid)
	t2c := make(map[rune]grid)

	roomType := rune(byte(0))
	ps := none
	for _, line := range parse.Lines(input) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Room") {
			roomType = parseRoomType(line)
			ps = roomHeader
			continue
		}

		if len(line) == 0 {
			ps = ps.nextState()
			continue
		}

		if ps == roomComp {
			t2c[roomType] = append(t2c[roomType], []rune(line))
		}

		if ps == roomShape {
			t2s[roomType] = append(t2s[roomType], []rune(line))
		}
	}

	return t2s, t2c
}

func parseRoomType(input string) rune {
	idx := strings.Index(input, "\"")
	return rune(input[idx+1])
}

func computeDistances(types map[rune]grid) map[distKey]int {
	distances := make(map[distKey]int)
	for t, shape := range types {
		n := len(shape)
		for _, entryDoor := range directions {
			dir2steps := bfs(shape, doorPoint(entryDoor, n))
			for _, exitDoor := range directions {
				key := distKey{
					roomType: t,
					entry:    entryDoor,
					exit:     exitDoor,
				}

				distances[key] = dir2steps[exitDoor]
			}
		}
	}

	return distances
}

func bfs(g grid, start point) map[direction]int {
	q := []point{start}
	parents := make(map[point]*point)
	parents[start] = nil

	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		for _, mod := range dir2mod {
			neighbor := n.add(mod)
			if _, ok := parents[neighbor]; ok {
				continue
			}

			if !g.isValid(neighbor) || g.getPt(neighbor) != '.' {
				continue
			}

			q = append(q, neighbor)
			parents[neighbor] = &n
		}
	}

	dir2steps := make(map[direction]int)
	for _, dir := range directions {
		dir2steps[dir] = countSteps(parents, doorPoint(dir, len(g)))
	}

	return dir2steps
}

func countSteps(parents map[point]*point, goal point) int {
	steps := 0
	for p := parents[goal]; p != nil; p = parents[*p] {
		steps++
	}

	return steps
}

// ---------------------------------------------------------------------------
// Block abstraction
//
// A level-0 block is a mundane room. A level-k block of type X is an n×n grid
// of level-(k-1) blocks laid out by X's template. A level-k block has n^k doors
// on each side; door (side, idx) belongs to the edge sub-block at position
// idx / n^(k-1) along that side, where it is that sub-block's door
// idx % n^(k-1) on the same side.

type door struct {
	side direction
	idx  int64
}

type memoKey struct {
	roomType rune
	level    int
	entry    door
}

type liveKey struct {
	roomType rune
	level    int
	side     direction
}

type solver struct {
	templates map[rune]grid
	rooms     map[distKey]int
	n         int
	pow       []int64 // pow[k] = n^k

	memo map[memoKey]map[door]int
	live map[liveKey][]int64
}

func newSolver(input string) *solver {
	shapes, templates := parseRooms(input)
	n := len(templates[topType])
	pow := []int64{1}
	for range 20 {
		pow = append(pow, pow[len(pow)-1]*int64(n))
	}

	return &solver{
		templates: templates,
		rooms:     computeDistances(shapes),
		n:         n,
		pow:       pow,
		memo:      make(map[memoKey]map[door]int),
		live:      make(map[liveKey][]int64),
	}
}

// subDoor maps a door of a level-k block to (row, col) of the edge sub-block
// that owns it and the corresponding door on that sub-block.
func (s *solver) subDoor(level int, d door) (int, int, door) {
	sub := s.pow[level-1]
	pos := int(d.idx / sub)
	inner := door{side: d.side, idx: d.idx % sub}
	last := s.n - 1
	switch d.side {
	case U:
		return 0, pos, inner
	case D:
		return last, pos, inner
	case L:
		return pos, 0, inner
	}
	return pos, last, inner
}

// blockDoor is the inverse of subDoor: the door of the level-k block that a
// sub-block's door at (r, c) becomes, if it lies on the block's boundary.
func (s *solver) blockDoor(level, r, c int, d door) (door, bool) {
	sub := s.pow[level-1]
	last := s.n - 1
	switch d.side {
	case U:
		return door{U, int64(c)*sub + d.idx}, r == 0
	case D:
		return door{D, int64(c)*sub + d.idx}, r == last
	case L:
		return door{L, int64(r)*sub + d.idx}, c == 0
	}
	return door{R, int64(r)*sub + d.idx}, c == last
}

// distance returns, for a block of the given type and level entered through
// entry, the cost to reach each of its doors (unreachable doors are absent).
func (s *solver) distance(roomType rune, level int, entry door) map[door]int {
	key := memoKey{roomType, level, entry}
	if res, ok := s.memo[key]; ok {
		return res
	}

	res := make(map[door]int)
	if level == 0 {
		for _, exit := range directions {
			if exit == entry.side {
				continue
			}
			if steps := s.rooms[distKey{roomType, entry.side, exit}]; steps > 0 {
				res[door{exit, 0}] = steps
			}
		}
	} else {
		r, c, d := s.subDoor(level, entry)
		res = s.dijkstra(roomType, level, []node{{r: r, c: c, d: d}}, nil)
	}

	s.memo[key] = res
	return res
}

// liveDoors lists the doors on one side of a block that lead to some other
// door of that block. Dead doors can never be part of a path, so the top level
// skips them. A live door of a level-k block must also be live on its edge
// sub-block, so each level only has to check the survivors from the level
// below — this filtering is what keeps the candidate count from growing n×
// per level.
func (s *solver) liveDoors(roomType rune, level int, side direction) []int64 {
	key := liveKey{roomType, level, side}
	if res, ok := s.live[key]; ok {
		return res
	}

	var res []int64
	if level == 0 {
		if len(s.distance(roomType, 0, door{side, 0})) > 0 {
			res = []int64{0}
		}
	} else {
		sub := s.pow[level-1]
		for pos := range s.n {
			r, c, _ := s.subDoor(level, door{side, int64(pos) * sub})
			subType := s.templates[roomType][r][c]
			for _, idx := range s.liveDoors(subType, level-1, side) {
				d := door{side, int64(pos)*sub + idx}
				if len(s.distance(roomType, level, d)) > 0 {
					res = append(res, d.idx)
				}
			}
		}
	}

	s.live[key] = res
	return res
}

// node is a state in the Dijkstra over a block's sub-blocks: standing on door
// d of sub-block (r, c). If out is set, d is a door of the block itself that
// we've just left through; otherwise we're about to enter sub-block (r, c).
type node struct {
	r, c int
	d    door
	out  bool
}

// dijkstra runs over the n×n sub-blocks of a level-k block of roomType from
// the given entry nodes (all at cost 0). If stopSide is nil it returns the
// cost to every reachable block door; otherwise it returns as soon as it pops
// a block door on stopSide, with that single door's cost.
func (s *solver) dijkstra(roomType rune, level int, starts []node, stopSide *direction) map[door]int {
	tmpl := s.templates[roomType]
	dist := make(map[node]int)
	pq := &nodeHeap{}
	for _, st := range starts {
		dist[st] = 0
		heap.Push(pq, item{st, 0})
	}

	push := func(nd node, cost int) {
		if old, ok := dist[nd]; ok && old <= cost {
			return
		}
		dist[nd] = cost
		heap.Push(pq, item{nd, cost})
	}

	res := make(map[door]int)
	for pq.Len() > 0 {
		it := heap.Pop(pq).(item)
		cur, cost := it.n, it.cost
		if cost > dist[cur] {
			continue
		}

		if cur.out {
			res[cur.d] = cost
			if stopSide != nil && cur.d.side == *stopSide {
				return res
			}
			continue
		}

		subType := tmpl[cur.r][cur.c]
		for exit, w := range s.distance(subType, level-1, cur.d) {
			if bd, onEdge := s.blockDoor(level, cur.r, cur.c, exit); onEdge {
				push(node{d: bd, out: true}, cost+w)
				continue
			}

			mod := dir2mod[exit.side]
			next := node{
				r: cur.r + mod.y,
				c: cur.c + mod.x,
				d: door{side: exit.side.opposite(), idx: exit.idx},
			}
			push(next, cost+w+1)
		}
	}

	return res
}

// solve finds the shortest path across the whole map: from any left door to
// any right door of a block of topType built from `expansions` levels of
// recursion below the template.
func (s *solver) solve(expansions int) int {
	level := expansions + 1
	var starts []node
	for r := range s.n {
		subType := s.templates[topType][r][0]
		for _, idx := range s.liveDoors(subType, level-1, L) {
			starts = append(starts, node{r: r, c: 0, d: door{L, idx}})
		}
	}

	right := R
	for d, cost := range s.dijkstra(topType, level, starts, &right) {
		if d.side == R {
			return cost
		}
	}
	return -1
}

type item struct {
	n    node
	cost int
}

type nodeHeap []item

func (h nodeHeap) Len() int           { return len(h) }
func (h nodeHeap) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h nodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *nodeHeap) Push(x any)        { *h = append(*h, x.(item)) }
func (h *nodeHeap) Pop() any {
	old := *h
	it := old[len(old)-1]
	*h = old[:len(old)-1]
	return it
}
