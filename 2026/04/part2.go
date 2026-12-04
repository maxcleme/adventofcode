package _04

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var part2Cmd = &cobra.Command{
	Use: "part2",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/04/input")
		if err != nil {
			return err
		}
		code := strings.ReplaceAll(string(f), "\n", "")
		fmt.Println(newBarcode(code).minInstruction())
		return nil
	},
}
