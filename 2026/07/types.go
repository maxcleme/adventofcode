package _07

import (
	"bufio"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/maxcleme/adventofcode/linearalgebra"
)

type plan struct {
	variableIndex map[string]int
	systemX       [][]float64
	systemY       [][]float64
}

func newPlan(input string) plan {
	// find number of unique variables
	nbVars := uniqueVars(input)
	// associate each variable with a unique index
	variableIndex := map[string]int{}
	for i, v := range nbVars {
		variableIndex[v] = i
	}
	// create a system of equations for X and Y coordinates
	systemX, systemY := createSystem(variableIndex, input)
	return plan{variableIndex, systemX, systemY}
}

func createSystem(index map[string]int, input string) ([][]float64, [][]float64) {
	var systemX [][]float64
	var systemY [][]float64
	scanner := bufio.NewScanner(strings.NewReader(input))
	for scanner.Scan() {
		// convert each line into
		// a1*x1 + a2*x2 + ... + an*xn = X position
		// a1*y1 + a2*y2 + ... + an*yn = Y position
		rowX := make([]float64, len(index)+1)
		rowY := make([]float64, len(index)+1)

		text := scanner.Text()
		if group := regexp.MustCompile(`^([A-Z]+) is between (.*) and (.*)$`).FindAllStringSubmatch(text, -1); len(group) > 0 {
			object := group[0][1]
			a := group[0][2]
			b := group[0][3]

			// eg. VV is between WWKKDD and HMM
			// 0*x1 + 0*x2 + 1*x(VV) + -0.5*x(WWKKDD) + -0.5*x(HMM) + ... + an*xn = 0
			// 0*y1 + 0*y2 + 1*y(VV) + -0.5*y(WWKKDD) + -0.5*y(HMM) + ... + an*yn = 0
			rowX[index[object]], rowX[index[a]], rowX[index[b]], rowX[len(index)] = 2, -1, -1, 0
			rowY[index[object]], rowY[index[a]], rowY[index[b]], rowY[len(index)] = 2, -1, -1, 0
		}
		if group := regexp.MustCompile(`^([A-Z]+) is (.*) from ([A-Z]+)$`).FindAllStringSubmatch(text, -1); len(group) > 0 {
			object := group[0][1]
			x, y := parseCoordinate(group[0][2])
			ref := group[0][3]

			// eg. FWGDJ is +33,+113 from CS
			// 0*x1 + 0*x2 + 1*x(FWGDJ) + -1*x(CS) + ... + an*xn = 33
			// 0*y1 + 0*y2 + 1*y(FWGDJ) + -1*y(CS) + ... + an*yn = 113
			rowX[index[object]], rowX[index[ref]], rowX[len(index)] = 1, -1, float64(x)
			rowY[index[object]], rowY[index[ref]], rowY[len(index)] = 1, -1, float64(y)
		}
		if group := regexp.MustCompile(`^([A-Z]+) is at (.*)$`).FindAllStringSubmatch(text, -1); len(group) > 0 {
			object := group[0][1]
			x, y := parseCoordinate(group[0][2])

			// eg. WTWBD is at 12048,13466
			// 0*x1 + 0*x2 + 1*x(WTWBD) + ... + an*xn = 12048
			// 0*y1 + 0*y2 + 1*y(WTWBD) + ... + an*yn = 13466
			rowX[index[object]], rowX[len(index)] = 1, float64(x)
			rowY[index[object]], rowY[len(index)] = 1, float64(y)

		}
		systemX = append(systemX, rowX)
		systemY = append(systemY, rowY)
	}
	return systemX, systemY
}

func uniqueVars(input string) []string {
	scanner := bufio.NewScanner(strings.NewReader(input))
	variables := map[string]struct{}{}
	for scanner.Scan() {
		text := scanner.Text()
		if group := regexp.MustCompile(`^([A-Z]+) is between (.*) and (.*)$`).FindAllStringSubmatch(text, -1); len(group) > 0 {
			variables[group[0][1]] = struct{}{}
			variables[group[0][2]] = struct{}{}
			variables[group[0][3]] = struct{}{}
		}
		if group := regexp.MustCompile(`^([A-Z]+) is .* from ([A-Z]+)$`).FindAllStringSubmatch(text, -1); len(group) > 0 {
			variables[group[0][1]] = struct{}{}
			variables[group[0][2]] = struct{}{}
		}
		if group := regexp.MustCompile(`^([A-Z]+) is at .*$`).FindAllStringSubmatch(text, -1); len(group) > 0 {
			variables[group[0][1]] = struct{}{}
		}
	}
	return slices.Collect(maps.Keys(variables))
}

func parseCoordinate(s string) (int, int) {
	parts := strings.Split(s, ",")
	x, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
	y, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
	return x, y
}

func (p plan) find(object string) (int, int) {
	return int(linearalgebra.Resolve(p.systemX)[p.variableIndex[object]]),
		int(linearalgebra.Resolve(p.systemY)[p.variableIndex[object]])
}
