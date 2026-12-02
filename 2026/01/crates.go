package _01

import (
	"slices"
)

type crates []int

func (c crates) part1() int {
	counts := map[int]int{}
	for _, v := range c {
		counts[v]++
	}
	var tuples [][2]int
	for k, v := range counts {
		tuples = append(tuples, [2]int{k, v})
	}
	slices.SortFunc(tuples, func(a, b [2]int) int {
		return b[1] - a[1]
	})
	return tuples[0][0] * tuples[1][0] * tuples[2][0]
}

func (c crates) part2() int {
	counts := map[int]int{}
	for _, v := range c {
		counts[v]++
	}
	var tuples [][2]int
	for k, v := range counts {
		tuples = append(tuples, [2]int{k, v})
	}
	slices.SortFunc(tuples, func(a, b [2]int) int {
		return a[1] - b[1]
	})
	return tuples[0][0] * tuples[1][0] * tuples[2][0]
}
