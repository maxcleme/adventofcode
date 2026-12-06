package _05

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart2(t *testing.T) {
	m, err := newMicrowave("[9] [*9] [/2] [1->9] [oct] [bksp]")
	require.NoError(t, err)
	require.Equal(t, 35332647, m.sumUniqueNumber())
}
