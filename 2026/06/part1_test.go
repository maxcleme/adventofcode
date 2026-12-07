package _06

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 6, newGrid(`7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`).mostConnectedNode())
}
