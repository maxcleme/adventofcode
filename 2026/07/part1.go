package _07

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part1Cmd = &cobra.Command{
	Use: "part1",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/07/input")
		if err != nil {
			return err
		}
		fmt.Println(newPlan(string(f)).find("SHOVEL"))
		return nil
	},
}
