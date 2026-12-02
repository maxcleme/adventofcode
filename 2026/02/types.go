package _02

import "strings"

type program struct {
	input     string
	cursor    string
	distances map[string]map[string]int
}

func newProgram(input string) program {
	return program{input: input, cursor: "r", distances: map[string]map[string]int{
		// roygbv
		"r": {
			"r": 6,
			"o": 1,
			"y": 2,
			"g": 3,
			"b": 4,
			"v": 5,
		},
		"o": {
			"r": 5,
			"o": 6,
			"y": 1,
			"g": 2,
			"b": 3,
			"v": 4,
		},
		"y": {
			"r": 4,
			"o": 5,
			"y": 6,
			"g": 1,
			"b": 2,
			"v": 3,
		},
		"g": {
			"r": 3,
			"o": 4,
			"y": 5,
			"g": 6,
			"b": 1,
			"v": 2,
		},
		"b": {
			"r": 2,
			"o": 3,
			"y": 4,
			"g": 5,
			"b": 6,
			"v": 1,
		},
		"v": {
			"r": 1,
			"o": 2,
			"y": 3,
			"g": 4,
			"b": 5,
			"v": 6,
		},
	}}
}

func (p program) distance() int {
	d := 0
	for _, n := range p.input {
		d += p.distances[p.cursor][string(n)]
		p.cursor = string(n)
	}
	return d
}

func (p program) maxDistance() int {
	input := p.input
	rewrite := ""
	for _, d := range []string{"r", "v", "b", "g", "y", "o"} {
		for range strings.Count(input, d) {
			rewrite += d
		}
	}
	return newProgram(rewrite).distance()
}
