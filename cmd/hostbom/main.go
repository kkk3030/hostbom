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

const version = "0.4.0-dev"
const usage = `Usage: hostbom <command> [--project directory]

Commands:
  scan      Print the local platform inventory as JSON
  scan-report Print inventory JSON and write version counts to stderr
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
	case "scan", "scan-report", "cyclonedx":
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		s := collect()
		if args[0] == "scan-report" {
			versionReport(errOut, s)
		}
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
	versionReport(out, s)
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

// Each row goes into exactly one column. Link-time numbers cannot confirm an installed release.
func versionReport(out io.Writer, s model.Snapshot) {
	fmt.Fprintln(out, "HostBOM", version, "バージョン取得状況（件数）")
	fmt.Fprintln(out, "対象 | 合計 | 版あり | 名前・配置から推定 | ビルド番号のみ | Mach-O番号のみ | 不明")
	show := func(area string, rows []model.Item) {
		if len(rows) == 0 {
			return
		}
		var known, inferred, build, abi, missing int
		for _, it := range rows {
			switch {
			case it.Version != "" && (it.VersionSource == "filename" || it.VersionSource == "directory" || it.VersionSource == "homebrew_directory" || it.VersionSource == "dist-info directory"):
				inferred++
			case it.Version != "":
				known++
			case it.Build != "":
				build++
			case it.MachO != "":
				abi++
			default:
				missing++
			}
		}
		fmt.Fprintf(out, "%s | %d | %d | %d | %d | %d | %d\n", area, len(rows), known, inferred, build, abi, missing)
	}
	var apps, pkgs []model.Item
	for _, a := range s.Applications {
		apps = append(apps, model.Item{Version: a.Version, Build: a.Build})
	}
	for _, p := range s.Packages {
		pkgs = append(pkgs, model.Item{Version: p.Version, VersionSource: p.VersionSource})
	}
	show("applications", apps)
	show("packages", pkgs)
	for _, area := range []string{"frameworks", "libraries", "bundled_libraries", "imports", "receipts", "kernel_extensions", "system_extensions", "python", "npm", "ruby", "go_build", "rust_build", "bundled_java", "node_runtime", "venv", "dotnet", "composer_installed", "browser_extensions", "safari_extensions", "php"} {
		show(area, s.Details[area])
	}
	fmt.Fprintln(out, "imports はリンク時の参照です。pkgレシートは記録時点の版です。脆弱性は未判定です。")
}
