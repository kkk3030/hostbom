package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/kkk3030/hostbom/internal/collector"
	"github.com/kkk3030/hostbom/internal/model"
)

const version = "0.3.0-dev"
const usage = `Usage: hostbom <command> [--project directory]

Commands:
  scan      Print the local platform inventory as JSON
  cyclonedx Export a CycloneDX 1.6 JSON software inventory
  check     Run a macOS smoke test and print only status and counts
  version   Print the development version
  help      Show this help

The initial scan is incomplete. No vulnerability scanning is performed.`

func main() {
	args := os.Args[1:]
	project := ""
	if len(args) == 3 && args[1] == "--project" && (args[0] == "scan" || args[0] == "check" || args[0] == "cyclonedx") {
		dir, err := filepath.Abs(args[2])
		info, statErr := os.Lstat(dir)
		if args[2] == "" || err != nil || statErr != nil || !info.IsDir() || dir == "/" {
			fmt.Fprintln(os.Stderr, "Invalid project directory")
			os.Exit(1)
		}
		project = dir
		args = args[:1]
	}
	os.Exit(run(args, os.Stdout, os.Stderr, func() model.Snapshot {
		return collector.CollectProject(context.Background(), version, project)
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
	case "check":
		return check(out, collect())
	case "scan", "cyclonedx":
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		s := collect()
		var payload any = s
		if args[0] == "cyclonedx" {
			payload = bom(s)
		}
		if err := encoder.Encode(payload); err != nil {
			fmt.Fprintln(errOut, "Could not write inventory.")
			return 1
		}
	default:
		fmt.Fprintln(errOut, "Unknown command. Run hostbom help.")
		return 1
	}
	return 0
}

func check(out io.Writer, s model.Snapshot) int {
	if s.Platform.OS != "darwin" {
		fmt.Fprintln(out, "SKIP: macOS required")
		return 2
	}
	for _, c := range s.Coverage {
		if rows, ok := s.Details[c.Area]; ok {
			fmt.Fprintf(out, "%s: %s (%d) %s\n", c.Area, c.Status, len(rows), c.Reason)
			continue
		}
		fmt.Fprintf(out, "%s: %s %s\n", c.Area, c.Status, c.Reason)
	}
	fmt.Fprintf(out, "applications=%d packages=%d\n", len(s.Applications), len(s.Packages))
	if s.Platform.OSVersion == "" || s.Platform.OSBuild == "" || s.Hardware == nil || s.Hardware.Model == "" || s.Hardware.MemoryBytes == 0 {
		fmt.Fprintln(out, "FAIL: missing OS or hardware information")
		return 1
	}
	for _, app := range s.Applications {
		if app.Name != "" && app.BundleID != "" && app.Version != "" {
			fmt.Fprintln(out, "PASS: macOS, hardware and application metadata")
			return 0
		}
	}
	fmt.Fprintln(out, "FAIL: no complete application metadata")
	return 1
}
