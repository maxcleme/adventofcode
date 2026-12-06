package _05

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	m, err := newMicrowave("[9] [*9] [/2] [1->9] [oct] [bksp]")
	require.NoError(t, err)
	require.Equal(t, 4268, m.sumCombinations(3))
}

func TestAppendCmd(t *testing.T) {
	require.Equal(t, 3, appendCmd{3}.apply(0))
	require.Equal(t, 33, appendCmd{3}.apply(3))
}

func TestMultiplyCmd(t *testing.T) {
	require.Equal(t, 0, multiplyCmd{11}.apply(0))
	require.Equal(t, 1353, multiplyCmd{11}.apply(123))
}

func TestDivideCmd(t *testing.T) {
	require.Equal(t, 16, divideCmd{7}.apply(118))
	require.Equal(t, 2, divideCmd{7}.apply(16))
}

func TestReplaceCmd(t *testing.T) {
	require.Equal(t, 808, replaceCmd{1, 8}.apply(101))
	require.Equal(t, 8, replaceCmd{0, 8}.apply(0))
}

func TestOctalCmd(t *testing.T) {
	require.Equal(t, 173, octalCmd{}.apply(123))
	require.Equal(t, 255, octalCmd{}.apply(173))
}

func TestBackspaceCmd(t *testing.T) {
	require.Equal(t, 2, backspaceCmd{}.apply(26))
	require.Equal(t, 0, backspaceCmd{}.apply(2))
	require.Equal(t, 0, backspaceCmd{}.apply(0))
}
