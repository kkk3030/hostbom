package collector

import (
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/kkk3030/hostbom/internal/model"
)

func collectApplications(ctx context.Context, platform string) ([]model.Application, model.Coverage) {
	if platform != "darwin" {
		return nil, model.Coverage{Area: "applications", Status: "not_implemented"}
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return scanApps(ctx, []string{"/Applications", "/System/Applications"}, appJSON)
}

// plutil handles both binary and XML property lists. Keep paths out of argv.
func plistJSON(ctx context.Context, path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/plutil", "-convert", "json", "-o", "-", "-")
	cmd.Stdin = f
	return cmd.Output()
}

func scanApps(ctx context.Context, roots []string, read func(context.Context, string) ([]byte, error)) ([]model.Application, model.Coverage) {
	var apps []model.Application
	coverage := model.Coverage{Area: "applications", Source: "Info.plist", Status: "collected"}
	readable := false
	for _, root := range roots {
		rootOK := false
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				if path == root {
					rootOK = false
				}
				coverage.Status = "partial"
				coverage.Reason = "walk_error"
				return nil
			}
			if !d.IsDir() {
				return nil
			}
			if path == root {
				rootOK = true
			}
			if !strings.EqualFold(filepath.Ext(path), ".app") {
				return nil
			}
			app := readApp(ctx, path, read)
			if app.Version == "" || app.BundleID == "" {
				coverage.Reason = "missing_app_metadata"
				coverage.Status = "partial"
			}
			apps = append(apps, app)
			return filepath.SkipDir
		})
		readable = readable || rootOK
		if err != nil {

			coverage.Status = "partial"
			coverage.Reason = "timeout"
			break
		}
	}
	if !readable {
		coverage.Status = "unavailable"
	}
	return apps, coverage
}

func readApp(ctx context.Context, path string, read func(context.Context, string) ([]byte, error)) model.Application {
	app := model.Application{Name: strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))}
	contents := filepath.Join(path, "Contents")
	info := filepath.Join(contents, "Info.plist")
	if d, err := os.Lstat(contents); err != nil || !d.IsDir() {
		return app
	}
	if f, err := os.Lstat(info); err != nil || !f.Mode().IsRegular() {
		return app
	}
	data, err := read(ctx, info)
	var fields map[string]any
	if err != nil || json.Unmarshal(data, &fields) != nil {
		return app
	}
	field := func(keys ...string) string {
		for _, key := range keys {
			s, _ := fields[key].(string)
			if s = strings.TrimSpace(s); s != "" && !strings.Contains(s, "/") {
				return s
			}
		}
		return ""
	}
	if name := field("CFBundleDisplayName", "CFBundleName"); name != "" {
		app.Name = name
	}
	app.Version = cleanVersion(field("CFBundleShortVersionString"))
	app.Build = cleanVersion(field("CFBundleVersion"))
	if app.Version != "" {
		app.VersionSource = "CFBundleShortVersionString"
	}
	app.BundleID = field("CFBundleIdentifier")
	return app
}

// A plist can contain dates or binary data that cannot be converted to JSON.
func appJSON(ctx context.Context, path string) ([]byte, error) {
	b, err := plistJSON(ctx, path)
	if err == nil {
		return b, nil
	}
	fields := map[string]string{}
	for _, key := range []string{"CFBundleIdentifier", "CFBundleShortVersionString", "CFBundleVersion", "CFBundleName"} {
		if ctx.Err() != nil {
			break
		}
		child, cancel := context.WithTimeout(ctx, time.Second)
		value, e := exec.CommandContext(child, "/usr/bin/plutil", "-extract", key, "raw", "-o", "-", path).Output()
		cancel()
		if e == nil {
			fields[key] = strings.TrimSpace(string(value))
		}
	}
	return json.Marshal(fields)
}
