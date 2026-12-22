package collector

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kkk3030/hostbom/internal/model"
)

func TestScanApps(t *testing.T) {
	root := t.TempDir()
	fixture := func(name, data string) {
		dir := filepath.Join(root, name, "Contents")
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "Info.plist"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	fixture("Tools/Example.app", `{"CFBundleName":"Demo","CFBundleVersion":"42","CFBundleShortVersionString":"1.2","CFBundleIdentifier":"org.example.demo"}`)
	fixture("Tools/Example.app/Contents/Helper.app", "{}")
	read := func(_ context.Context, path string) ([]byte, error) { return os.ReadFile(path) }
	ctx := context.Background()
	apps, c := scanApps(ctx, []string{root}, read)
	if c.Status != "collected" || len(apps) != 1 || apps[0] != (model.Application{Name: "Demo", Version: "1.2", Build: "42", VersionSource: "CFBundleShortVersionString", BundleID: "org.example.demo"}) {
		t.Fatalf("%+v %+v", apps, c)
	}
	fixture("Z.app", "invalid")
	apps, c = scanApps(ctx, []string{root}, read)
	if c.Status != "partial" || len(apps) != 2 || apps[1] != (model.Application{Name: "Z"}) {
		t.Fatalf("%+v %+v", apps, c)
	}
	apps, c = scanApps(ctx, []string{filepath.Join(root, "missing")}, read)
	if c.Status != "unavailable" || len(apps) != 0 {
		t.Fatalf("%+v %+v", apps, c)
	}
}
