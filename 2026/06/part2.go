package _06

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part2Cmd = &cobra.Command{
	Use: "part2",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/06/input")
		if err != nil {
			return err
		}
		fmt.Println(newGrid(string(f)).coordinate(47, 30, 29, 59, 56, 35, 2026))
		return nil
	},
}
