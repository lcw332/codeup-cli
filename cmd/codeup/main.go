package main

import (
	"fmt"
	"os"

	"github.com/lcw332/codeup-cli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
