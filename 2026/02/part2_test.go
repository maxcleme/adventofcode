package _02

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart2(t *testing.T) {
	require.Equal(t, 32, newProgram("rybryb").maxDistance())
	require.Equal(t, 33, newProgram("vrvbvg").maxDistance())
	require.Equal(t, 55, newProgram("groovyyoyo").maxDistance())
	require.Equal(t, 103, newProgram("roygbvroygbvroygbv").maxDistance())
}
