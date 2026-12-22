package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/kkk3030/hostbom/internal/collector"
	"github.com/kkk3030/hostbom/internal/model"
)

const version = "0.1.0-dev"
const usage = `Usage: hostbom <command>

Commands:
  scan      Print the initial local platform inventory as JSON
  version   Print the development version
  help      Show this help

The initial scan is incomplete. No vulnerability scanning is performed.`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, func() model.Snapshot {
		return collector.Collect(context.Background(), version)
	}))
}

func run(args []string, out, errOut io.Writer, collect func() model.Snapshot) int {
	if len(args) == 0 {
		fmt.Fprintln(out, usage)
		return 0
	}

	if len(args) != 1 {
		fmt.Fprintln(errOut, "Unexpected arguments. Run hostbom help.")
		return 1
	}

	switch args[0] {
	case "help", "--help", "-h":
		fmt.Fprintln(out, usage)
	case "version", "--version":
		fmt.Fprintln(out, version)
	case "scan":
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(collect()); err != nil {
			fmt.Fprintln(errOut, "Could not write inventory.")
			return 1
		}
	default:
		fmt.Fprintln(errOut, "Unknown command. Run hostbom help.")
		return 1
	}
	return 0
}
