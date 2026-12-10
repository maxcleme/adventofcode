package _08

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part2Cmd = &cobra.Command{
	Use: "part2",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/08/input")
		if err != nil {
			return err
		}
		fmt.Println(newPasswordGenerator(string(f)).generateWithOffset(100_000_000_000_000))
		return nil
	},
}
