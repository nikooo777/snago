package main

import (
	"os"

	"github.com/nikooo777/snago/app"

	"github.com/charmbracelet/log"
)

var version = "dev"

func main() {
	log.SetReportTimestamp(true)
	exitCode := app.Run(os.Args[1:], version)
	os.Exit(exitCode)
}
