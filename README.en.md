# HostBOM

[日本語](README.md) · **English**

[Development priorities, open questions, and quality criteria (Japanese)](docs/considerations.md)

HostBOM is a command-line tool for inspecting applications, libraries, hardware, macOS, and security settings on a Mac. It exports a host inventory as JSON and a software bill of materials (SBOM) as **CycloneDX 1.6 JSON**.

Scans run on demand and process results locally. HostBOM has no background agent, automatic uploads, CVE matching, or remediation. **An unknown version leaves vulnerability status unresolved.**

## Get started on a Mac

Development targets Apple Silicon and Intel Macs running macOS 12 or later. Windows and Linux have limited coverage.

### If you have the v0.4 development ZIP with the executable

1. Extract the entire ZIP. Keep `Start.command` and the `bin` folder together.
2. Double-click `Start.command`. You do not need Go or administrator privileges.
3. Allow a few minutes. Finder opens with the summary file `versions.txt` selected. The detailed `inventory.json` is in the same folder. Each run creates a new `HostBOM-…` folder in your home directory.

Apple has not notarized this development build. If macOS blocks it, you can build from source below. GitHub’s **Code → Download ZIP** provides source code.

### If you are starting from GitHub

Install Git and Go 1.22 or later, then run these commands in Terminal. The first build may download dependencies.

```sh
git clone https://github.com/kkk3030/hostbom.git
cd hostbom
go build -o hostbom ./cmd/hostbom
./hostbom version
./hostbom check
```

For a source ZIP, open the extracted directory containing `go.mod` and start at the `go build` line. Run `./hostbom help` to see the commands in your build. **v0.3 does not include `scan-report`.** The version summary was added in the v0.4 development build.

`check` runs a scan and displays a summary. A `PASS` means HostBOM read the OS version and build, hardware model, memory size, and the name, version, and identifier of at least one application. It does not guarantee complete coverage or a secure system.

## Choose a command

| Goal | Command |
| --- | --- |
| Check collection status | `./hostbom check` |
| Display the detailed inventory | `./hostbom scan` |
| Display the software bill of materials | `./hostbom cyclonedx` |
| Include a trusted development project | `./hostbom check --project "$HOME/Projects/demo"` |

Use `--project` with `check`, `scan`, or `cyclonedx`. Replace the example path with an existing project directory.

### Save results

Create a private output directory outside the repository. Each command runs a separate scan.

```sh
umask 077
out=$(mktemp -d "$HOME/HostBOM-XXXXXX")
./hostbom scan > "$out/inventory.json"
./hostbom cyclonedx > "$out/bom.cdx.json"
echo "$out"
```

In v0.4, replace the `scan` line above with the following command to save the inventory and counts from the same scan. `scan-report` writes JSON to standard output and the Japanese summary to standard error.

```sh
./hostbom scan-report > "$out/inventory.json" 2> "$out/versions.txt"
```

## Collection scope

| Category | Sources and limits |
| --- | --- |
| OS and hardware | macOS version and build, model, CPU, GPU, memory, storage, NVMe, USB, and selected firmware fields |
| Applications and packages | Standard application folders, Homebrew Cellar and Caskroom, pkg receipts, and installation history. Historical records may include removed software |
| Libraries | Frameworks, dylibs, bundled libraries, and direct Mach-O imports. Static and runtime dependencies may be missing |
| Development tools | Python environments, npm, Electron, Java, Go, Rust, Ruby, .NET, Mono, PHP, and Composer. Caches and lockfiles do not establish current use |
| Browsers and virtualization | Extension candidates for Chromium-based browsers, Firefox, and Safari, local Docker socket listings, and VM bundle formats. Guest operating systems are outside the scan |
| System settings | Services, startup entries, kernel and system extensions, networking, DNS, SIP, FileVault, firewall, and Gatekeeper |

See `coverage` in `inventory.json` for each category. `collected` means the requested collection succeeded, `partial` indicates limited coverage, `not_detected` means no matches in the searched locations, and `unavailable` means collection was unsuccessful. Permission issues, parsing errors, and timeouts may appear in the status or `reason` field.

CycloneDX includes a selection of OS, application, package, and library records. It excludes settings, installation history, and unresolved imports. It does not provide a complete dependency graph.

## Read the v0.4 version summary

| Report column | Interpretation |
| --- | --- |
| 版あり | Version from metadata or another record. A pkg receipt reflects the version recorded at installation |
| 名前・配置から推定 | Version inferred from a filename or location such as a Homebrew directory |
| ビルド番号のみ | Only the build number from `CFBundleVersion` is available |
| Mach-O 番号のみ | Only internal binary numbers are available. Entries under `imports` reflect link time |
| 不明 | No usable version information |

For example, a framework with `version` set to `2.1` and `build` set to `410` has product version `2.1`. Check `version_source` for the source. HostBOM never substitutes `build` or `macho_versions` for product versions in the SBOM. Multiple applications may reference the same component, so adding the counts will overstate the number of distinct products.

## Privacy and development

Inventory files can reveal application names, extension IDs, private module names, and DNS settings. **Keep real inventories and SBOMs out of public repositories and issues.** For troubleshooting, review the summary from a successful run before sharing it.

Run `go test ./...` and `go vet ./...` after making changes. [Architecture](docs/architecture.md) · [Contributing](CONTRIBUTING.md)

A project license has yet to be selected.
