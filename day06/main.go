// https://adventofcode.com/2026/day/6
package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/dfryer1193/AoC-2026/internal/runner"
	"github.com/dfryer1193/mjolnir/utils/set"
)

type graph map[int]set.Set[int]

func main() {
	runner.Main(part1, part2)
}

func part1(input string) any {
	connections := parse(input)
	if len(connections) == 0 {
		return -1
	}

	center := make([]int, 0)
	minMax := math.MaxInt
	for node := range connections {
		distances := getDistances(connections, []int{node}, map[int]int{node: 0}, 0)
		if len(distances) < len(connections) {
			return -1
		}
		_, maxDist := findMaxDistance(distances)
		if maxDist < minMax {
			minMax = maxDist
			center = []int{node}
		} else if maxDist == minMax {
			center = append(center, node)
		}
	}
	sort.Ints(center)

	return center[0]
}

type point struct {
	id int
	x  int
	y  int
}

var Target = 2026
var Fixed = []point{
	point{id: 1, x: 47, y: 30},
	point{id: 2, x: 29, y: 59},
	point{id: 3, x: 56, y: 35},
}

func part2(input string) any {
	connections := parse(input)
	pointSets := make([]set.Set[point], 0)

	var corners []int
	for id, n := range connections {
		if len(n) != 2 {
			continue
		}

		corners = append(corners, id)
	}

	c0distances := getDistances(connections, []int{corners[0]}, map[int]int{corners[0]: 0}, 0)
	idx := 1
	dist := math.MaxInt
	for i := idx; i < len(corners); i++ {
		if c0distances[corners[i]] < dist {
			idx = i
			dist = c0distances[corners[i]]
		}

		if c0distances[corners[i]] > dist {
			break
		}
	}

	c1distances := getDistances(connections, []int{corners[idx]}, map[int]int{corners[idx]: 0}, 0)

	localTgtPt := distancesToPoint(Target, c0distances[Target], c1distances[Target], dist)

	for _, p := range Fixed {
		localPt := distancesToPoint(p.id, c0distances[p.id], c1distances[p.id], dist)
		sx := localPt.x - localTgtPt.x
		sy := localPt.y - localTgtPt.y
		t0 := point{
			id: Target,
			x:  p.x + sx,
			y:  p.y + sy,
		}
		t1 := point{
			id: Target,
			x:  p.x - sx,
			y:  p.y + sy,
		}
		t2 := point{
			id: Target,
			x:  p.x + sx,
			y:  p.y - sy,
		}
		t3 := point{
			id: Target,
			x:  p.x - sx,
			y:  p.y - sy,
		}
		t4 := point{
			id: Target,
			x:  p.x + sy,
			y:  p.y + sx,
		}
		t5 := point{
			id: Target,
			x:  p.x - sy,
			y:  p.y + sx,
		}
		t6 := point{
			id: Target,
			x:  p.x + sy,
			y:  p.y - sx,
		}
		t7 := point{
			id: Target,
			x:  p.x - sy,
			y:  p.y - sx,
		}
		pointSets = append(pointSets, set.New(t0, t1, t2, t3, t4, t5, t6, t7))
	}

	intersection := pointSets[0]
	for _, pset := range pointSets[1:] {
		intersection = intersection.Intersection(pset)
	}

	// This should never happen
	if len(intersection) == 0 {
		fmt.Println("No common point!")
		return "0,0"
	}

	if len(intersection) > 1 {
		fmt.Println("Multiple common points:", intersection)
	}

	location := intersection.Items()[0]
	return strconv.Itoa(location.x) + "," + strconv.Itoa(location.y)
}

func parse(input string) graph {
	out := make(graph)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		parts := strings.Split(line, "-")
		n, _ := strconv.Atoi(parts[0])
		vals, ok := out[n]
		if !ok {
			vals = set.New[int]()
		}
		conns := strings.Split(parts[1], ",")
		for _, conn := range conns {
			val, _ := strconv.Atoi(conn)
			vals.Add(val)

			if _, ok := out[val]; !ok {
				out[val] = set.New(n)
				continue
			}

			out[val].Add(n)
		}

		out[n] = vals
	}

	return out
}

func getDistances(g graph, frontier []int, distances map[int]int, depth int) map[int]int {
	if len(frontier) == 0 {
		return distances
	}

	next := make([]int, 0)
	for _, node := range frontier {
		for _, neighbor := range g[node].Items() {
			if _, seen := distances[neighbor]; !seen {
				distances[neighbor] = depth + 1
				next = append(next, neighbor)
			}
		}
	}

	return getDistances(g, next, distances, depth+1)
}

func findMaxDistance(distances map[int]int) ([]int, int) {
	outNodes := make([]int, 0)
	maxDistance := -1

	for tgtNode, dist := range distances {
		if dist < maxDistance {
			continue
		}

		if dist == maxDistance {
			outNodes = append(outNodes, tgtNode)
			continue
		}

		outNodes = []int{tgtNode}
		maxDistance = dist
	}

	return outNodes, maxDistance
}

func distancesToPoint(id int, d1 int, d2 int, width int) point {
	x := (d1 - d2 + width) / 2
	y := d1 - x
	return point{
		id: id,
		x:  x,
		y:  y,
	}
}
