package _01

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var part2Cmd = &cobra.Command{
	Use: "part2",
	RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.Open("./2026/01/input")
		if err != nil {
			return err
		}

		var c crates
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			l := scanner.Text()
			id, err := strconv.Atoi(strings.TrimSpace(l))
			if err != nil {
				return err
			}
			c = append(c, id)
		}
		fmt.Println(c.part2())
		return nil
	},
}
