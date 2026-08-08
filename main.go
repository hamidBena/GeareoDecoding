package main

import (
	"bufio"
	"fmt"
	"os"

	"gear/internal/embedder"
)

func main() {
	app := &App{
		reader:   bufio.NewReader(os.Stdin),
		transfer: embedder.NewTransfer(),
	}

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
