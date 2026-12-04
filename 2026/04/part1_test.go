package _04

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPart1(t *testing.T) {
	require.Equal(t, 3, newBarcode("rgbrgbrgbr").minInstruction())
	require.Equal(t, 2, newBarcode("?rv").minInstruction())
	require.Equal(t, 5, newBarcode("o??v???y").minInstruction())
	require.Equal(t, 4, newBarcode("??bg?v??").minInstruction())
	require.Equal(t, 1, newBarcode("??b?????").minInstruction())
	require.Equal(t, 1, newBarcode("???").minInstruction())
}
