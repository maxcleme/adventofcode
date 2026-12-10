package _08

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, "a", newPasswordGenerator(`Seed: abcde
Password start: 1
Password length: 1`).generate())
	require.Equal(t, "a", newPasswordGenerator(`Seed: abcde
Password start: 6
Password length: 1`).generate())
	require.Equal(t, "cb", newPasswordGenerator(`Seed: abcde
Password start: 7
Password length: 2`).generate())
	require.Equal(t, "edc", newPasswordGenerator(`Seed: abcde
Password start: 9
Password length: 3`).generate())
	require.Equal(t, "caed", newPasswordGenerator(`Seed: abcde
Password start: 12
Password length: 4`).generate())
	require.Equal(t, "ebcae", newPasswordGenerator(`Seed: abcde
Password start: 16
Password length: 5`).generate())
	require.Equal(t, "cdebca", newPasswordGenerator(`Seed: abcde
Password start: 21
Password length: 6`).generate())
	require.Equal(t, "accdebc", newPasswordGenerator(`Seed: abcde
Password start: 27
Password length: 7`).generate())
	require.Equal(t, "deaccdeb", newPasswordGenerator(`Seed: abcde
Password start: 34
Password length: 8`).generate())
	require.Equal(t, "bedeaccde", newPasswordGenerator(`Seed: abcde
Password start: 42
Password length: 9`).generate())
	require.Equal(t, "acbedeaccd", newPasswordGenerator(`Seed: abcde
Password start: 51
Password length: 10`).generate())
	require.Equal(t, "ceacbedeacc", newPasswordGenerator(`Seed: abcde
Password start: 61
Password length: 11`).generate())
	require.Equal(t, "dceacbed", newPasswordGenerator(`Seed: abcde
Password start: 60
Password length: 8`).generate())
}
