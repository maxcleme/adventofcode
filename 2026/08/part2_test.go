package _08

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart2(t *testing.T) {
	require.Equal(t, "edebcaac", newPasswordGenerator(`Seed: abcde
Password start: 60
Password length: 8`).generateWithOffset(100_000_000_000_000))
}
