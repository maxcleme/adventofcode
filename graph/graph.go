package graph

import (
	"maps"
	"math"
)

type Graph[T comparable] map[T]*Node[T]

type Node[T comparable] struct {
	Value T
	Nodes []*Node[T]
}

func NewGraph[T comparable]() Graph[T] {
	return Graph[T]{}
}

func AppendNode[T comparable](g Graph[T], from T, to T) Graph[T] {
	graph := maps.Clone(g)
	if _, ok := graph[from]; !ok {
		graph[from] = &Node[T]{Value: from}
	}
	if _, ok := graph[to]; !ok {
		graph[to] = &Node[T]{Value: to}
	}
	graph[from].Nodes = append(graph[from].Nodes, graph[to])
	graph[to].Nodes = append(graph[to].Nodes, graph[from])
	return graph
}

func ShortestPaths[T comparable](g Graph[T], from T) map[T][]T {
	distances := map[T]int{}
	prev := map[T]T{}
	q := map[T]struct{}{}
	for k := range g {
		distances[k] = math.MaxInt
		q[k] = struct{}{}
	}
	distances[from] = 0
	for len(q) > 0 {
		var candidate T
		for k := range q {
			if _, ok := distances[candidate]; !ok || distances[k] < distances[candidate] {
				candidate = k
			}
		}
		delete(q, candidate)
		for _, n := range g[candidate].Nodes {
			alternative := distances[candidate] + 1 // our graph struct does not have weights so we assume all vertices to be equal distances
			if alternative < distances[n.Value] {
				distances[n.Value] = alternative
				prev[n.Value] = candidate
			}
		}
	}
	paths := map[T][]T{}
	for k := range g {
		if k == from {
			continue
		}
		var path []T
		for curr := k; curr != from; curr = prev[curr] {
			path = append([]T{curr}, path...)
		}
		if len(path) > 0 {
			paths[k] = path
		}
	}
	return paths
}
