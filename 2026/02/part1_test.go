package _02

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 11, newProgram("roygbv").distance())
	require.Equal(t, 30, newProgram("vbgyor").distance())
	require.Equal(t, 35, newProgram("vvvvvv").distance())
}
