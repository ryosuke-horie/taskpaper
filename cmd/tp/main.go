package main

import (
	"os"

	"github.com/r-horie/taskpaper/cmd/tp/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
