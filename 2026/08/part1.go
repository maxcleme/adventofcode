package _08

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var part1Cmd = &cobra.Command{
	Use: "part1",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/08/input")
		if err != nil {
			return err
		}
		fmt.Println(newPasswordGenerator(string(f)).generate())
		return nil
	},
}
