package model

// Snapshot is an initial, intentionally incomplete host inventory.
type Snapshot struct {
	SchemaVersion  string            `json:"schema_version"`
	ScannerVersion string            `json:"scanner_version"`
	CollectedAt    string            `json:"collected_at"`
	Platform       Platform          `json:"platform"`
	Packages       []Package         `json:"packages,omitempty"`
	Applications   []Application     `json:"applications,omitempty"`
	Hardware       *Hardware         `json:"hardware,omitempty"`
	Details        map[string][]Item `json:"details,omitempty"`
	Coverage       []Coverage        `json:"coverage"`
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
	Reason string `json:"reason,omitempty"`
	Source string `json:"source,omitempty"`
}

// Hardware contains non-unique machine characteristics.
type Hardware struct {
	Model       string `json:"model,omitempty"`
	MemoryBytes uint64 `json:"memory_bytes,omitempty"`
}

type Application struct {
	VersionSource string `json:"version_source,omitempty"`
	Build         string `json:"build,omitempty"`
	Name          string `json:"name"`
	Version       string `json:"version,omitempty"`
	BundleID      string `json:"bundle_id,omitempty"`
}

type Package struct {
	VersionSource string `json:"version_source,omitempty"`
	Kind          string `json:"kind"`
	Name          string `json:"name"`
	Version       string `json:"version"`
}

type Item struct {
	VersionSource string `json:"version_source,omitempty"`
	Build         string `json:"build,omitempty"`
	BundleID      string `json:"bundle_id,omitempty"`
	MachO         string `json:"macho_versions,omitempty"`
	Name          string `json:"name"`
	Version       string `json:"version,omitempty"`
	Value         string `json:"value,omitempty"`
}
