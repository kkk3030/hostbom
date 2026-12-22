# HostBOM: Architecture and scope

## Purpose

Generate a local, machine-readable inventory of a host's observed configuration. Do not perform vulnerability assessment or endpoint monitoring. Downstream tools may consume the exported BOM.

## Proposed architecture

```mermaid
flowchart TD
    CLI[CLI] --> Runner[Scan runner]
    Runner --> Mac[macOS collector]
    Runner --> Win[Windows collector - planned]
    Runner --> Linux[Linux collector - planned]
    Mac --> Normalize[Normalization and coverage]
    Win --> Normalize
    Linux --> Normalize
    Normalize --> Privacy[Privacy filter]
    Privacy --> JSON[Local JSON inventory]
    Privacy --> CDX[CycloneDX 1.6 JSON]
```

## Scope

| Area | Initial plan | Future work |
|---|---|---|
| OS | macOS version, build; platform metadata | Windows and Linux details |
| Applications | macOS app metadata | Windows and Linux inventory |
| Packages | Homebrew formulae and casks | OS package managers and opt-in language environments |
| Hardware | Basic CPU, memory and storage metadata | Drivers and firmware where available |
| Output | JSON with coverage metadata | CycloneDX JSON; consider CSV |
| Network | No external calls | Optional import/export interoperability only |

The table records the initial plan. See the [current collection scope](../README.en.md) and [open design questions and quality criteria (Japanese)](considerations.md) for the v0.4 development baseline.

## Data model and coverage

- Preserve the original version and trustworthy identifiers; normalize without guessing package identifiers or dependencies.
- Record the scanner version, timestamp, component type, evidence source and collection status.
- Distinguish successfully collected, partial, unsupported, and not-yet-implemented areas.
- Treat the inventory as a snapshot, not a guarantee of complete system coverage.
- Map confirmed software components to SBOM types. Represent hardware separately or as valid hardware components in a combined BOM; don't invent dependency edges.

## Privacy and runtime

- Read-only collection; do not modify system settings or elevate permissions automatically.
- No network access, daemon, or database in the initial implementation.
- Avoid usernames, serial numbers, tokens, credentials, browser history and document contents.
- Use an allowlisted executable and fixed arguments for each external command, with bounded execution time.
- Never commit a real machine's inventory; test with synthetic or sanitized fixtures.
- Unknown or unavailable data must remain unknown.

## Roadmap

1. Establish CLI and snapshot schema (initial scaffold).
2. Implement macOS application, Homebrew and basic hardware collectors; test partial failures.
3. Normalize component identities and implement validated CycloneDX output.
4. Add Windows and Linux collectors after the model is stable.

Diffing and graphical reporting are out of the initial scope. Vulnerability matching, vulnerability feeds, and remediation are excluded from the project.

## Related projects

- [cdxgen](https://github.com/cdxgen/cdxgen) — existing OBOM/HBOM generator and a useful interoperability benchmark.
- [osquery](https://github.com/osquery/osquery) — endpoint inventory collection.
- [CycloneDX](https://cyclonedx.org/) — standard BOM model.

The existence of these projects means host BOM generation itself is not a novel capability. HostBOM will focus on a small, explicit, locally executed collection and export workflow. Its value must be validated against existing tools.
