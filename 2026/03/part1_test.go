package _03

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 1, newForest(`
#...#
.....
.....
.....
#...#`).squares())
	require.Equal(t, 1, newForest(`
.#..#
.....
.....
.#..#
.....`).squares())
	require.Equal(t, 1, newForest(`
.....
.....
.##..
.##..
.....
`).squares())
	require.Equal(t, 1, newForest(`
#.###
.##.#
##.##
.#.#.
.##.#`).squares())
	require.Equal(t, 2, newForest(`
#..#
.##.
.##.
#..#`).squares())
	require.Equal(t, 2, newForest(`
#...#
.....
..#.#
.....
#.#.#`).squares())
	require.Equal(t, 2, newForest(`
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`).squares())
	require.Equal(t, 2, newForest(`
.##..
.##.#
.....
#.##.
..##.`).squares())
	require.Equal(t, 5, newForest(`
#.#.#
.....
#.#.#
.....
#.#.#`).squares())
	require.Equal(t, 30, newForest(`
#####
#####
#####
#####
#####`).squares())

}
