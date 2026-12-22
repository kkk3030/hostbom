package model

// Snapshot is an initial, intentionally incomplete host inventory.
type Snapshot struct {
	SchemaVersion string     `json:"schema_version"`
	ScannerVersion string    `json:"scanner_version"`
	CollectedAt string       `json:"collected_at"`
	Platform Platform        `json:"platform"`
	Coverage []Coverage      `json:"coverage"`
}

// Platform describes the current execution platform. ScannerArch is the
// executable's architecture, not a claim about the physical CPU.
type Platform struct {
	OS          string `json:"os"`
	ScannerArch string `json:"scanner_arch"`
	OSVersion   string `json:"os_version,omitempty"`
	OSBuild     string `json:"os_build,omitempty"`
}

type Coverage struct {
	Area   string `json:"area"`
	Status string `json:"status"`
	Source string `json:"source,omitempty"`
}
