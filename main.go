package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/log"
)

var version = "dev"

func main() {
	log.SetReportTimestamp(true)

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "serve":
		runServe(os.Args[2:])
	case "replay":
		runReplay(os.Args[2:])
	case "inspect":
		runInspect(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println("snago", version)
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "snago - HTTP request capture & replay")
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  snago serve  [-addr :8080] [-dir ./dumps] [-verbose]  Start capturing requests")
	fmt.Fprintln(os.Stderr, "  snago replay [-target URL] <file.gob>       Replay a captured request")
	fmt.Fprintln(os.Stderr, "  snago inspect <file.gob>                    Inspect a captured request")
}
