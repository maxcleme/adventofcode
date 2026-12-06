package _05

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part1Cmd = &cobra.Command{
	Use: "part1",
	RunE: func(cmd *cobra.Command, args []string) error {
		input, err := os.ReadFile("./2026/05/input")
		if err != nil {
			return err
		}
		m, err := newMicrowave(string(input))
		if err != nil {
			return err
		}
		fmt.Println(m.sumCombinations(3))
		return nil
	},
}
