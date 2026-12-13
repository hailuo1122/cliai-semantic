package main

import (
	"os"

	"github.com/hailuo1122/cliai-semantic/internal/app"
)

func main() {
	os.Exit(app.Run(os.Args[1:], os.Stdout, os.Stderr))
}
