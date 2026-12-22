package main

import "github.com/kkk3030/hostbom/internal/model"

type component struct {
	Type    string `json:"type"`
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Group   string `json:"group,omitempty"`
}

// Exclude caches, receipts and unresolved imports from installed software.
func bom(s model.Snapshot) map[string]any {
	components := []component{}
	seen := map[component]bool{}
	add := func(c component) {
		if c.Name != "" && !seen[c] {
			components = append(components, c)
			seen[c] = true
		}
	}
	add(component{"operating-system", s.Platform.OS, s.Platform.OSVersion, ""})
	for _, a := range s.Applications {
		add(component{"application", a.Name, a.Version, a.BundleID})
	}
	for _, p := range s.Packages {
		add(component{"application", p.Name, p.Version, "homebrew-" + p.Kind})
	}
	for _, area := range []string{"python", "npm", "ruby", "frameworks", "libraries", "go_build", "rust_build", "bundled_java", "bundled_libraries", "node_runtime", "venv", "dotnet", "composer_installed", "browser_extensions", "safari_extensions"} {
		for _, it := range s.Details[area] {
			add(component{"library", it.Name, it.Version, area})
		}
	}
	return map[string]any{"bomFormat": "CycloneDX", "specVersion": "1.6", "version": 1, "components": components}
}
