package linearalgebra

import "math"

func Resolve(system [][]float64) []float64 {
	// Go implementation of https://en.wikipedia.org/wiki/Gaussian_elimination#Pseudocode
	m, n := len(system), len(system[0])
	h, k := 0, 0
	for h < len(system) && k < n {
		iMax := h
		for i := h; i < m; i++ {
			if math.Abs(system[i][k]) > math.Abs(system[h][k]) {
				iMax = i
			}
		}
		if system[iMax][k] == 0 {
			k++
			continue
		}
		system[h], system[iMax] = system[iMax], system[h]
		for i := h + 1; i < m; i++ {
			f := system[i][k] / system[h][k]
			system[i][k] = 0
			for j := k + 1; j < n; j++ {
				system[i][j] = system[i][j] - system[h][j]*f
			}
		}
		h++
		k++
	}

	// Find pivot positions
	pivots := map[int]int{}
	for i := 0; i < m; i++ {
		for j := 0; j < n-1; j++ {
			if system[i][j] != 0 {
				pivots[j] = i
				break
			}
		}
	}
	// Mark non-pivot columns as free variables
	freeVars := map[int]struct{}{}
	for j := 0; j < n-1; j++ {
		if _, ok := pivots[j]; !ok {
			freeVars[j] = struct{}{}
		}
	}
	// Back substitution to find solution
	solution := make([]float64, n-1)
	for j := n - 2; j >= 0; j-- {
		if _, ok := freeVars[j]; ok {
			// Free variable, can be set to any value (e.g., 0)
			solution[j] = 0
			continue
		}
		i := pivots[j]
		sum := system[i][n-1]
		for k := j + 1; k < n-1; k++ {
			sum -= system[i][k] * solution[k]
		}
		solution[j] = sum / system[i][j]
	}
	return solution
}
