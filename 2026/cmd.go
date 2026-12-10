package _2026

import (
	_01 "github.com/maxcleme/adventofcode/2026/01"
	_02 "github.com/maxcleme/adventofcode/2026/02"
	_03 "github.com/maxcleme/adventofcode/2026/03"
	_04 "github.com/maxcleme/adventofcode/2026/04"
	_05 "github.com/maxcleme/adventofcode/2026/05"
	_06 "github.com/maxcleme/adventofcode/2026/06"
	_07 "github.com/maxcleme/adventofcode/2026/07"
	_08 "github.com/maxcleme/adventofcode/2026/08"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use: "2026",
}

func init() {
	RootCmd.AddCommand(_01.RootCmd)
	RootCmd.AddCommand(_02.RootCmd)
	RootCmd.AddCommand(_03.RootCmd)
	RootCmd.AddCommand(_04.RootCmd)
	RootCmd.AddCommand(_05.RootCmd)
	RootCmd.AddCommand(_06.RootCmd)
	RootCmd.AddCommand(_07.RootCmd)
	RootCmd.AddCommand(_08.RootCmd)
}
