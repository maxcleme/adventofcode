package _04

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var part1Cmd = &cobra.Command{
	Use: "part1",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.ReadFile("./2026/04/input")
		if err != nil {
			return err
		}
		c := 0
		s := bufio.NewScanner(bytes.NewReader(f))
		for s.Scan() {
			c += newBarcode(strings.TrimSpace(s.Text())).minInstruction()
		}
		fmt.Println(c)
		return nil
	},
}
