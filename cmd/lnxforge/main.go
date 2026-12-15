package main

import (
	"os"

	"github.com/icrmahin/LNXForge/internal/app"
)

var version = "dev"

func main() {
	os.Exit(app.Run(version, os.Args[1:]))
}
