package _03

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part2Cmd = &cobra.Command{
	Use: "part2",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/03/input")
		if err != nil {
			return err
		}
		fmt.Println(newForest(string(f)).potentiallyRotatedSquares())
		return nil
	},
}
