# Contributing to HostBOM

This project is at an early development stage.

## Development

```sh
go test ./...
go run ./cmd/hostbom help
go run ./cmd/hostbom scan
```

Use synthetic fixtures for tests. Do not commit raw host snapshots, credentials, serial numbers, account names, private paths, or other personally identifying data.

Before proposing a feature, check that it fits the collection-and-export scope. Vulnerability databases, CVE matching, remediation, and persistent surveillance are not goals.

For a bug report, include the version, OS family/version, steps to reproduce, expected behavior, and sanitized output. Report suspected security issues without including credentials or real inventory details publicly.
