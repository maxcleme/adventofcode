package _06

import (
	"bufio"
	"slices"
	"strconv"
	"strings"

	"github.com/maxcleme/adventofcode/graph"
)

type grid struct {
	g graph.Graph[int]
}

func newGrid(input string) grid {
	g := grid{graph.NewGraph[int]()}
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		l := scanner.Text()
		parts := strings.Split(l, "-")
		from, _ := strconv.Atoi(parts[0])
		for _, v := range strings.Split(parts[1], ",") {
			to, _ := strconv.Atoi(v)
			g.g = graph.AppendNode(g.g, from, to)
		}
	}
	return g
}

func (g grid) mostConnectedNode() int {
	var corners []int
	for k, v := range g.g {
		// corner only have 2 connections
		if len(v.Nodes) == 2 {
			corners = append(corners, k)
		}
	}
	// center is the point with the same distance from each corner
	distances := map[int]map[int][]int{
		corners[0]: graph.ShortestPaths(g.g, corners[0]),
		corners[1]: graph.ShortestPaths(g.g, corners[1]),
		corners[2]: graph.ShortestPaths(g.g, corners[2]),
		corners[3]: graph.ShortestPaths(g.g, corners[3]),
	}
	for node := range g.g {
		d1 := distances[corners[0]][node]
		d2 := distances[corners[1]][node]
		d3 := distances[corners[2]][node]
		d4 := distances[corners[3]][node]
		if len(d1) == len(d2) && len(d2) == len(d3) && len(d3) == len(d4) {
			return node
		}
	}
	return -1
}

func (g grid) coordinate(x1, y1, x2, y2, x3, y3 int, id int) (int, int) {
	var corners []int
	for k, v := range g.g {
		// corner only have 2 connections
		if len(v.Nodes) == 2 {
			corners = append(corners, k)
		}
	}

	// find all 4 outbounds borders
	// which is the shortest path between 2 corners
	var borders [][]int
	for i := 0; i < len(corners); i++ {
		for j := i + 1; j < len(corners); j++ {
			borders = append(borders, append([]int{corners[i]}, graph.ShortestPaths(g.g, corners[i])[corners[j]]...))
		}
	}
	// remove the diagonal segments
	d := slices.MaxFunc(borders, func(a, b []int) int {
		return len(a) - len(b)
	})
	borders = slices.DeleteFunc(borders, func(s []int) bool {
		return len(s) == len(d)
	})

	// find which axis is which by projecting 1,2,3 coordinates on borders and see which one respects the order of the coordinates
	var xBottomAxisCandidate [][]int
	var xTopAxisCandidate [][]int
	var yLeftAxisCandidate [][]int
	var yRightAxisCandidate [][]int
	for {
		for _, candidates := range [][][]int{xBottomAxisCandidate, xTopAxisCandidate, yLeftAxisCandidate, yRightAxisCandidate} {
			if len(candidates) == 1 {
				borders = slices.DeleteFunc(borders, func(s []int) bool {
					return slices.Equal(s, candidates[0])
				})
			}
		}
		if len(xBottomAxisCandidate) != 1 {
			xBottomAxisCandidate = nil
			for _, b := range borders {
				if y1 < y2 && len(projectPointOnSegment(g.g, 1, b)) >= len(projectPointOnSegment(g.g, 2, b)) {
					continue
				}
				if y1 < y3 && len(projectPointOnSegment(g.g, 1, b)) >= len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				if y2 < y3 && len(projectPointOnSegment(g.g, 2, b)) >= len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				xBottomAxisCandidate = append(xBottomAxisCandidate, b)
			}
		}
		if len(xTopAxisCandidate) != 1 {
			xTopAxisCandidate = nil
			for _, b := range borders {
				if y1 >= y2 && len(projectPointOnSegment(g.g, 1, b)) < len(projectPointOnSegment(g.g, 2, b)) {
					continue
				}
				if y1 >= y3 && len(projectPointOnSegment(g.g, 1, b)) < len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				if y2 >= y3 && len(projectPointOnSegment(g.g, 2, b)) < len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				xTopAxisCandidate = append(xTopAxisCandidate, b)
			}
		}
		if len(yRightAxisCandidate) != 1 {
			yRightAxisCandidate = nil
			for _, b := range borders {
				if x1 >= x2 && len(projectPointOnSegment(g.g, 1, b)) < len(projectPointOnSegment(g.g, 2, b)) {
					continue
				}
				if x1 >= x3 && len(projectPointOnSegment(g.g, 1, b)) < len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				if x2 >= x3 && len(projectPointOnSegment(g.g, 2, b)) < len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				yRightAxisCandidate = append(yRightAxisCandidate, b)
			}
		}
		if len(yLeftAxisCandidate) != 1 {
			yLeftAxisCandidate = nil
			for _, b := range borders {
				if x1 < x2 && len(projectPointOnSegment(g.g, 1, b)) >= len(projectPointOnSegment(g.g, 2, b)) {
					continue
				}
				if x1 < x3 && len(projectPointOnSegment(g.g, 1, b)) >= len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				if x2 < x3 && len(projectPointOnSegment(g.g, 2, b)) >= len(projectPointOnSegment(g.g, 3, b)) {
					continue
				}
				yLeftAxisCandidate = append(yLeftAxisCandidate, b)
			}
		}
		if len(yLeftAxisCandidate) == 1 && len(yRightAxisCandidate) != 1 {
			yRightAxisCandidate = [][]int{opposite(borders, yLeftAxisCandidate[0])}
		}
		if len(yRightAxisCandidate) == 1 && len(yLeftAxisCandidate) != 1 {
			yLeftAxisCandidate = [][]int{opposite(borders, yRightAxisCandidate[0])}
		}
		if len(xBottomAxisCandidate) == 1 && len(xTopAxisCandidate) != 1 {
			xTopAxisCandidate = [][]int{opposite(borders, xBottomAxisCandidate[0])}
		}
		if len(xTopAxisCandidate) == 1 && len(xBottomAxisCandidate) != 1 {
			xBottomAxisCandidate = [][]int{opposite(borders, xTopAxisCandidate[0])}
		}
		if len(xBottomAxisCandidate) == 1 && len(xTopAxisCandidate) == 1 && len(yLeftAxisCandidate) == 1 && len(yRightAxisCandidate) == 1 {
			break
		}
	}
	normX, normY := len(projectPointOnSegment(g.g, 1, yLeftAxisCandidate[0])), len(projectPointOnSegment(g.g, 1, xBottomAxisCandidate[0]))
	pX, pY := len(projectPointOnSegment(g.g, id, yLeftAxisCandidate[0])), len(projectPointOnSegment(g.g, id, xBottomAxisCandidate[0]))
	diffX, diffY := x1-normX, y1-normY
	return pX + diffX, pY + diffY
}

func opposite(borders [][]int, border []int) []int {
	// opposite border is the one that does not share any first/last node with the given border
	i := slices.IndexFunc(borders, func(s []int) bool {
		return !slices.Contains(s, border[0]) && !slices.Contains(s, border[len(border)-1])
	})
	return borders[i]
}

func projectPointOnSegment(g graph.Graph[int], point int, segment []int) []int {
	paths := graph.ShortestPaths(g, point)
	var shortestPaths [][]int
	for _, p := range segment {
		shortestPaths = append(shortestPaths, paths[p])
	}
	return slices.MinFunc(shortestPaths, func(a, b []int) int {
		return len(a) - len(b)
	})
}
