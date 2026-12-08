package main

import (
	"os"

	"github.com/Anurag-spec1/mailbrief/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}

// when you run command go run main.go that wll execute the main funcn which will call execute funcn from cli package
