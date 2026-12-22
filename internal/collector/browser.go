package collector

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (e *evidence) dirs(path string) []string {
	entries, err := os.ReadDir(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		e.fail(err)
	}
	var dirs []string
	for _, d := range entries {
		if d.IsDir() {
			dirs = append(dirs, d.Name())
		}
	}
	return dirs
}

type preference struct {
	State          *int
	DisableReasons []int `json:"disable_reasons"`
}

func (e *evidence) preferences(profile string) map[string]preference {
	settings := map[string]preference{}
	for _, file := range []string{"Preferences", "Secure Preferences"} {
		var doc struct {
			Extensions struct{ Settings map[string]preference }
		}
		err := readJSON(filepath.Join(profile, file), &doc)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				e.fail(err)
			}
			continue
		}
		for k, v := range doc.Extensions.Settings {
			settings[k] = v
		}
	}
	return settings
}
func (inv inventory) browsers(ctx context.Context, home string) {
	e := inv["browser_extensions"]
	base := filepath.Join(home, "Library/Application Support")
	for _, browser := range []string{"Google/Chrome", "Google/Chrome Beta", "Chromium", "Microsoft Edge", "BraveSoftware/Brave-Browser", "Vivaldi", "Arc/User Data", "Firefox/Profiles"} {
		root := filepath.Join(base, browser)
		for i, p := range e.dirs(root) {
			if ctx.Err() != nil {
				e.fail(ctx.Err())
				return
			}
			profile := filepath.Join(root, p)
			label := strings.ReplaceAll(browser, "/", " ") + " #" + strconv.Itoa(i+1)
			if strings.HasPrefix(browser, "Firefox") {
				var doc struct {
					Addons []struct {
						ID, Version, Type string
						Active            *bool
					}
				}
				err := readJSON(filepath.Join(profile, "extensions.json"), &doc)
				if err != nil {
					if !errors.Is(err, fs.ErrNotExist) {
						e.fail(err)
					}
					files, err := os.ReadDir(filepath.Join(profile, "extensions"))
					if err != nil && !errors.Is(err, fs.ErrNotExist) {
						e.fail(err)
					}
					for _, f := range files {
						if strings.HasSuffix(f.Name(), ".xpi") {
							e.add(strings.TrimSuffix(f.Name(), ".xpi"), "", label+" unknown")
						}
					}
					continue
				}
				for _, a := range doc.Addons {
					if a.Type != "extension" {
						continue
					}
					state := "unknown"
					if a.Active != nil {
						state = "disabled"
						if *a.Active {
							state = "enabled"
						}
					}
					e.add(a.ID, a.Version, label+" "+state)
				}
				continue
			}
			ext := filepath.Join(profile, "Extensions")
			ids := e.dirs(ext)
			if len(ids) == 0 {
				continue
			}
			prefs := e.preferences(profile)
			for _, id := range ids {
				state := "unknown"
				if v, ok := prefs[id]; ok {
					if len(v.DisableReasons) > 0 || (v.State != nil && *v.State == 0) {
						state = "disabled"
					} else if v.State != nil && *v.State == 1 {
						state = "enabled"
					}
				}
				folder := filepath.Join(ext, id)
				for _, version := range e.dirs(folder) {
					var m struct{ Version string }
					if err := readJSON(filepath.Join(folder, version, "manifest.json"), &m); err != nil {
						e.fail(err)
						continue
					}
					e.add(id, m.Version, label+" "+state)
				}
			}
		}
	}
}
