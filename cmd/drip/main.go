package main

import (
	"fmt"
	"os"

	"github.com/infinichain-io/drip/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "drip:", err)
		os.Exit(1)
	}
}
