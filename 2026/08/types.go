package _08

import (
	"bufio"
	"math"
	"strconv"
	"strings"
)

type passwordGenerator struct {
	seed   string
	start  int
	length int
}

func newPasswordGenerator(input string) passwordGenerator {
	scanner := bufio.NewScanner(strings.NewReader(input))
	scanner.Scan()
	seedLine := scanner.Text()
	scanner.Scan()
	startLine := scanner.Text()
	start, _ := strconv.Atoi(strings.TrimSpace(strings.Split(startLine, ":")[1]))
	scanner.Scan()
	lenLine := scanner.Text()
	length, _ := strconv.Atoi(strings.TrimSpace(strings.Split(lenLine, ":")[1]))
	return passwordGenerator{
		seed:   strings.TrimSpace(strings.Split(seedLine, ":")[1]),
		start:  start,
		length: length,
	}
}

func (gen passwordGenerator) generate() string {
	return gen.generateWithOffset(0)
}

func (gen passwordGenerator) generateWithOffset(offset int) string {
	p := ""
	for i := gen.start + offset; i < gen.start+gen.length+offset; i++ {
		p += charAt(gen.seed, i)
	}
	return p
}

func charAt(seed string, i int) string {
	// exit case
	// if i is less than or equal to the length of the seed, return the character at that position
	if i <= len(seed) {
		return string(seed[i-1])
	}
	// otherwise, we need to find the step at which the length of the password reaches at least i
	n := stepToReachLength(len(seed), i)
	// during step n, password length goes from len(seed) + sumN(1, n-1) to len(seed) + sumN(1, n)
	// the character at position i is the same as the character at position (to - i + n) in the seed
	to := len(seed) + sumN(1, n)
	dst := to - i + n
	return charAt(seed, dst)
}

func sumN(from, to int) int {
	if to < from {
		return 0
	}
	return (to - from + 1) * (from + to) / 2
}

func stepToReachLength(seedLength, l int) int {
	// seedLength(0) = seedLength
	// seedLength(1) = seedLength + 1
	// seedLength(2) = seedLength + 1 + 2
	// seedLength(3) = seedLength + 1 + 2 + 3
	// seedLength(n) = seedLength + 1 + 2 + ... + n = seedLength + n(n+1)/2

	// we need to find the smallest n such that seedLength + n(n+1)/2 >= l
	// seedLength + n(n+1)/2 >= l
	// n(n+1)/2 >= l - seedLength
	// n(n+1) >= 2(l - seedLength)
	// n^2 + n - 2(l - seedLength) >= 0
	// we can solve this quadratic equation to find the smallest n
	return int(math.Ceil(resolveQuadratic(1, 1, float64(-2*(l-seedLength)))))
}

func resolveQuadratic(a, b, c float64) float64 {
	delta := b*b - 4*a*c
	if delta < 0 {
		return -1
	}
	if delta == 0 {
		return -b / (2 * a)
	}
	sqrtDelta := math.Sqrt(delta)
	return (-b + sqrtDelta) / (2 * a)
}
