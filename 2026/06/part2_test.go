package _06

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart2(t *testing.T) {
	x, y := newGrid(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`).coordinate(11, 20, 10, 22, 12, 20, 7)
	require.Equal(t, 12, x)
	require.Equal(t, 22, y)
}
