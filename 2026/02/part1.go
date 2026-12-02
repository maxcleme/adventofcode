package _02

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part1Cmd = &cobra.Command{
	Use: "part1",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/02/input")
		if err != nil {
			return err
		}
		fmt.Println(newProgram(string(f)).distance())
		return nil
	},
}
