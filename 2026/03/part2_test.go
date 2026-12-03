package _03

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart2(t *testing.T) {
	require.Equal(t, 1, newForest(`
#...#
.....
.....
.....
#...#`).potentiallyRotatedSquares())
	require.Equal(t, 1, newForest(`
.#...
....#
.....
#.... 
...#.`).potentiallyRotatedSquares())
	require.Equal(t, 1, newForest(`
..#..
.....
#...#
.....
..#..`).potentiallyRotatedSquares())
	require.Equal(t, 1, newForest(`
....#..
.......
#......
.......
......#
.......
..#....`).potentiallyRotatedSquares())
	require.Equal(t, 6, newForest(`
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`).potentiallyRotatedSquares())
	require.Equal(t, 6, newForest(`
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`).potentiallyRotatedSquares())
	require.Equal(t, 5, newForest(`
#.###
.##.#
##.##
.#.#.
.##.#`).potentiallyRotatedSquares())
	require.Equal(t, 196, newForest(`
#######
#######
#######
#######
#######
#######
#######`).potentiallyRotatedSquares())
}
