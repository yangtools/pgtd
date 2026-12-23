package main

import (
	"fmt"
	"os"
)

const version = "0.0.1-dev"

func main() {
	if _, err := fmt.Fprintf(os.Stdout, "pgtd %s (scaffold initialized)\n", version); err != nil {
		os.Exit(1)
	}
}
