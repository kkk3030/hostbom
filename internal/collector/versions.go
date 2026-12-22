package collector

import (
	"context"
	"debug/macho"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"howett.net/plist"
)

func cleanVersion(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 128 || strings.ContainsAny(s, "/\\$\n\r\t") || strings.EqualFold(s, "unknown") {
		return ""
	}
	return s
}

func library(path string) item {
	it := item{Name: filepath.Base(path), Value: owner(path)}
	if strings.HasSuffix(it.Name, ".framework") {
		// Follow the framework's selected version, never guess from Versions/A.
		for _, rel := range []string{"Resources/Info.plist", "Versions/Current/Resources/Info.plist", "Info.plist"} {
			b, err := loadMeta(filepath.Join(path, rel))
			if err != nil {
				continue
			}
			var p struct{ CFBundleShortVersionString, CFBundleIdentifier, CFBundleVersion string }
			if _, err := plist.Unmarshal(b, &p); err != nil {
				continue
			}
			it.Version = cleanVersion(p.CFBundleShortVersionString)
			it.Build = cleanVersion(p.CFBundleVersion)
			it.BundleID = cleanVersion(p.CFBundleIdentifier)
			if it.Version != "" {
				it.VersionSource = "CFBundleShortVersionString"
			}
			break
		}
		return it
	}
	// Homebrew symlinks identify a keg, not necessarily a same-version library.
	// Keep Mach-O versions separate even when no upstream version is known.
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() {
		return it
	}
	eachMachO(path, func(f *macho.File) {
		for _, l := range f.Loads {
			raw := l.Raw()
			if len(raw) >= 24 && f.ByteOrder.Uint32(raw) == 0xd {
				appendMachO(&it, f, "LC_ID_DYLIB", f.ByteOrder.Uint32(raw[16:]), f.ByteOrder.Uint32(raw[20:]))
			}
		}
	})
	return it
}
func packedVersion(n uint32) string { return fmt.Sprintf("%d.%d.%d", n>>16, (n>>8)&255, n&255) }
func appendMachO(it *item, f *macho.File, kind string, current, compat uint32) {
	if current == 0 && compat == 0 {
		return
	}
	if it.MachO != "" {
		it.MachO += "; "
	}
	it.MachO += fmt.Sprintf("%s %s current=%s compatibility=%s", f.Cpu, kind, packedVersion(current), packedVersion(compat))
}
func eachMachO(path string, visit func(*macho.File)) error {
	fat, err := macho.OpenFat(path)
	if err == nil {
		defer fat.Close()
		for _, a := range fat.Arches {
			visit(a.File)
		}
		return nil
	}
	if err != macho.ErrNotFat {
		return err
	}
	f, err := macho.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	visit(f)
	return nil
}

func imports(path string) ([]item, error) {
	var rows []item
	seen := map[string]int{}
	err := eachMachO(path, func(f *macho.File) {
		for _, l := range f.Loads {
			lib, ok := l.(*macho.Dylib)
			if !ok {
				continue
			}
			idx, exists := seen[lib.Name]
			if !exists {
				idx = len(rows)
				seen[lib.Name] = idx
				rows = append(rows, item{Name: filepath.Base(lib.Name), Value: owner(path)})
			}
			appendMachO(&rows[idx], f, "LC_LOAD_DYLIB", lib.CurrentVersion, lib.CompatVersion)
		}
	})
	return rows, err
}

func receiptVersion(data []byte, id string) string {
	var p struct {
		ID      string `plist:"pkgid"`
		Version string `plist:"pkg-version"`
	}
	if _, err := plist.Unmarshal(data, &p); err != nil || p.ID != id {
		return ""
	}
	return cleanVersion(p.Version)
}
func (r report) receipts(rows []item) string {
	ctx, cancel := context.WithTimeout(r.ctx, 15*time.Second)
	defer cancel()
	r.ctx = ctx
	why := ""
	for i := range rows {
		if ctx.Err() != nil {
			return "timeout"
		}
		id := rows[i].Name
		if strings.HasPrefix(id, "-") {
			why = "invalid_identifier"
			continue
		}
		b, err := r.run("/usr/sbin/pkgutil", "--pkg-info-plist", id)
		if err != "" {
			why = err
			continue
		}
		v := receiptVersion(b, id)
		if v == "" {
			why = "missing_receipt_version"
			continue
		}
		rows[i].Version = v
		rows[i].VersionSource = "pkgutil:pkg-version"
	}
	return why
}

func labelVersions(details map[string][]item) {
	for area, source := range map[string]string{
		"go_build": "Go buildinfo", "rust_build": "cargo-auditable", "cargo_lock": "Cargo.lock",
		"composer_installed": "installed.json", "composer_lock": "composer.lock", "dotnet": ".deps.json",
		"browser_extensions": "browser_metadata", "venv": "dist-info directory", "node_runtime": "package.json", "npm": "package.json",
		"install_history": "system_profiler", "kernel_extensions": "kmutil", "system_extensions": "systemextensionsctl",
	} {
		for i, it := range details[area] {
			if it.Version != "" && it.VersionSource == "" {
				details[area][i].VersionSource = source
			}
		}
	}
}
