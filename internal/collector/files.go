package collector

import (
	"debug/macho"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var versionSuffix = regexp.MustCompile(`^(.+?)[-_](v?\d[0-9A-Za-z._+-]*)$`)

func metadata(path string) (item, bool) {
	f, err := os.Open(path)
	if err != nil {
		return item{}, false
	}
	defer f.Close()
	var m struct{ Name, Version string }
	if json.NewDecoder(io.LimitReader(f, 2<<20)).Decode(&m) != nil || m.Version == "" {
		return item{}, false
	}
	if filepath.Base(path) == "manifest.json" {
		m.Name = filepath.Base(filepath.Dir(filepath.Dir(path)))
	}
	if m.Name == "" || strings.Contains(m.Name, "/Users/") {
		return item{}, false
	}
	return item{Name: m.Name, Version: m.Version}, true
}

func imports(path string) ([]item, error) {
	var result []item
	seen := map[string]bool{}
	add := func(f *macho.File) error {
		libs, err := f.ImportedLibraries()
		for _, lib := range libs {
			name := filepath.Base(lib)
			if !seen[name] {
				result = append(result, item{Name: name, Value: filepath.Base(filepath.Dir(filepath.Dir(filepath.Dir(path))))})
				seen[name] = true
			}
		}
		return err
	}
	fat, err := macho.OpenFat(path)
	if err == nil {
		defer fat.Close()
		for _, arch := range fat.Arches {
			if err := add(arch.File); err != nil {
				return result, err
			}
		}
		return result, nil
	}
	if err != macho.ErrNotFat {
		return nil, err
	}
	f, err := macho.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return result, add(f)
}

func (r report) files() {
	home, _ := os.UserHomeDir()
	for _, q := range []struct{ area, patterns string }{
		{"startup", "/Library/LaunchAgents/*.plist|/Library/LaunchDaemons/*.plist|/System/Library/LaunchAgents/*.plist|/System/Library/LaunchDaemons/*.plist|~/Library/LaunchAgents/*.plist"},
		{"frameworks", "/System/Library/Frameworks/*.framework|/System/Library/PrivateFrameworks/*.framework|/Library/Frameworks/*.framework|/Applications/*.app/Contents/Frameworks/*.framework"},
		{"libraries", "/usr/lib/*.dylib|/usr/local/lib/*.dylib|/opt/homebrew/lib/*.dylib|/Applications/*.app/Contents/Frameworks/*.dylib"},
		{"imports", "/Applications/*.app/Contents/MacOS/*|/System/Applications/*.app/Contents/MacOS/*|/System/Applications/Utilities/*.app/Contents/MacOS/*"},
		{"python", "~/Library/Python/*/lib/python/site-packages/*.dist-info|~/Library/Python/*/lib/python*/site-packages/*.dist-info|/opt/homebrew/lib/python*/site-packages/*.dist-info|/usr/local/lib/python*/site-packages/*.dist-info|~/.pyenv/versions/*/lib/python*/site-packages/*.dist-info|/Library/Frameworks/Python.framework/Versions/*/lib/python*/site-packages/*.dist-info"},
		{"npm", "/opt/homebrew/lib/node_modules/*/package.json|/usr/local/lib/node_modules/*/package.json|~/.nvm/versions/node/*/lib/node_modules/*/package.json|/opt/homebrew/lib/node_modules/@*/*/package.json|/usr/local/lib/node_modules/@*/*/package.json"},
		{"java", "/Library/Java/JavaVirtualMachines/*.jdk|~/Library/Java/JavaVirtualMachines/*.jdk|~/.m2/repository/*/*/*/*/*.jar|~/.m2/repository/*/*/*/*/*/*.jar"},
		{"ruby", "~/.gem/ruby/*/specifications/*.gemspec|/Library/Ruby/Gems/*/specifications/*.gemspec|/opt/homebrew/lib/ruby/gems/*/specifications/*.gemspec"},
		{"go", "~/go/pkg/mod/*/*@v*|~/go/pkg/mod/*/*/*@v*|~/go/pkg/mod/*/*/*/*@v*"},
		{"rust", "~/.cargo/registry/src/*/*|~/.rustup/toolchains/*"},
		{"safari_extensions", "/Applications/*.app/Contents/PlugIns/*.appex"},
		{"virtual_machines", "~/Parallels/*.pvm|~/VirtualBox VMs/*/*.vbox|~/Virtual Machines.localized/*.vmwarevm|~/Library/Containers/com.utmapp.UTM/Data/Documents/*.utm"},
	} {
		var items []item
		why := "selected_paths_only"
		for _, pattern := range strings.Split(q.patterns, "|") {
			if strings.HasPrefix(pattern, "~") {
				if home == "" {
					continue
				}
				pattern = regexp.QuoteMeta(home) + pattern[1:]
			}
			paths, _ := filepath.Glob(pattern)
			for _, path := range paths {
				if r.ctx.Err() != nil {
					why = "timeout"
					break
				}
				info, err := os.Lstat(path)
				if err != nil {
					why = "metadata_error"
					continue
				}
				name := filepath.Base(path)
				it := item{Name: name}
				switch q.area {
				case "imports":
					if !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
						continue
					}
					libs, err := imports(path)
					if err != nil {
						why = "unreadable_or_non_macho"
					}
					items = append(items, libs...)
					continue
				case "npm", "safari_extensions":
					if strings.HasSuffix(name, ".appex") {
						b, err := plistJSON(r.ctx, filepath.Join(path, "Contents", "Info.plist"))
						var m struct {
							NSExtension struct {
								Point string `json:"NSExtensionPointIdentifier"`
							}
							CFBundleIdentifier, CFBundleShortVersionString string
						}
						if err != nil || json.Unmarshal(b, &m) != nil || !strings.Contains(m.NSExtension.Point, "safari") {
							continue
						}
						it = item{Name: m.CFBundleIdentifier, Version: m.CFBundleShortVersionString}
					} else if strings.HasSuffix(name, ".json") {
						if !info.Mode().IsRegular() {
							continue
						}
						var ok bool
						it, ok = metadata(path)
						if !ok {
							why = "metadata_error"
							continue
						}
					}
				case "virtual_machines":
					it = item{Name: strings.TrimPrefix(filepath.Ext(name), "."), Value: "bundle_detected"}
				case "go":
					it.Name, it.Version, _ = strings.Cut(name, "@")
				case "java", "python", "ruby", "rust":
					for _, suffix := range []string{".jar", ".dist-info", ".gemspec", ".jdk"} {
						name = strings.TrimSuffix(name, suffix)
					}
					if m := versionSuffix.FindStringSubmatch(name); m != nil {
						it.Name = m[1]
						it.Version = m[2]
					}
				}
				items = append(items, it)
			}
		}
		if len(items) == 0 && why == "selected_paths_only" {
			why = "not_detected"
		}
		r.record(q.area, "standard locations", items, why)
	}
}
