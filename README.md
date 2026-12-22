# HostBOM

HostBOM is a local-first host inventory and SBOM generation project. Its goal is to collect the configuration of a computer and export a portable, machine-readable inventory.

> **Status:** Initial development. The complete host inventory and CycloneDX exporter are not yet implemented.

## Goals

- Collect operating system, hardware, installed applications, and package metadata.
- Normalize information across macOS, Windows, and Linux.
- Export a local JSON inventory and, eventually, a CycloneDX BOM.
- Report collection coverage, missing permissions, and unsupported components rather than implying a complete inventory.
- Run on demand without a server, persistent agent, or external network calls.

## Non-goals

- CVE matching, vulnerability databases, and vulnerability lifecycle management.
- Endpoint monitoring, malware detection, remote management, or automatic remediation.
- Collecting secrets, credentials, browsing history, or document contents.
- Claiming exhaustive coverage of every installed component.

An external scanner can consume the exported BOM when vulnerability assessment is needed.

## Initial development

macOS is the first target. Windows and Linux are planned after the collection model and output format stabilize.

```sh
go run ./cmd/hostbom help
go run ./cmd/hostbom scan
```

The initial scaffold reports platform metadata and macOS version/build information where available. Applications, packages, hardware details, and CycloneDX output are planned features, not implemented functionality.

Do not commit real host inventory exports: they may contain identifying or security-relevant metadata.

## Documentation

- [Architecture and scope](docs/architecture.md)
- [Contribution guidance](CONTRIBUTING.md)

## 日本語概要

PC全体の構成情報を収集し、標準化して出力するローカル完結型ツールを目指します。最初はmacOSから開発し、Windows・Linuxへ段階的に拡張します。脆弱性管理機能は対象外です。

## License

Not yet selected. The repository is public, but an open-source license will be chosen before an official release.
