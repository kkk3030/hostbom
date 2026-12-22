package collector

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureFile(t *testing.T, root, name, data string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestEmbeddedArtifacts(t *testing.T) {
	root := t.TempDir()
	for name, data := range map[string]string{
		"Cargo.lock":                     "[[package]]\nname = \"demo\"\nversion = \"1.0\"\n",
		"composer.lock":                  `{"packages":[{"name":"org/demo","version":"3"}]}`,
		"vendor/composer/installed.json": `[{"name":"org/demo","version":"3"}]`,
		"demo.deps.json":                 `{"libraries":{"Test.Core/2.1":{}}}`,
		"Example.app/Contents/Resources/app/package.json":                `{"name":"demo","version":"2"}`,
		"Example.app/Contents/Frameworks/test.dylib":                     "",
		".venv/lib/python3/site-packages/example-1.0.dist-info/METADATA": "",
		"bin/php": "",
	} {
		fixtureFile(t, root, name, data)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.Create("META-INF/maven/org/demo/pom.properties")
	if err != nil {
		t.Fatal(err)
	}
	w.Write([]byte("groupId=org\nartifactId=demo\nversion=4"))
	if err = z.Close(); err != nil {
		t.Fatal(err)
	}
	fixtureFile(t, root, "Example.app/a.jar", buf.String())
	inv := newInventory()
	inv.walk(context.Background(), root, &evidence{})
	for _, a := range []string{"bundled_java", "cargo_lock", "composer_installed", "composer_lock", "dotnet", "venv", "php", "node_runtime", "bundled_libraries"} {
		if len(inv[a].rows) != 1 {
			t.Errorf("%s: %+v", a, inv[a])
		}
	}
	if inv["bundled_java"].rows[0].Name != "org:demo" {
		t.Fatal("missing Maven identity")
	}
}
func TestBrowsers(t *testing.T) {
	home := t.TempDir()
	base := "Library/Application Support/"
	profile := base + "Google/Chrome/private/"
	fixtureFile(t, home, profile+"Extensions/abc/1/manifest.json", `{"version":"1"}`)
	fixtureFile(t, home, profile+"Secure Preferences", `{"extensions":{"settings":{"abc":{"state":1}}},"token":"private"}`)
	fixtureFile(t, home, base+"Firefox/Profiles/private/extensions.json", `{"addons":[{"type":"extension","id":"xyz","version":"2","active":false}]}`)
	inv := newInventory()
	inv.browsers(context.Background(), home)
	b, _ := json.Marshal(inv["browser_extensions"].rows)
	if strings.Contains(string(b), "private") || !strings.Contains(string(b), "enabled") || !strings.Contains(string(b), "disabled") {
		t.Fatal(string(b))
	}
}
func TestRustAndFailures(t *testing.T) {
	var buf bytes.Buffer
	z := zlib.NewWriter(&buf)
	z.Write([]byte(`{"packages":[{"name":"demo","version":"1"}]}`))
	z.Close()
	e := &evidence{}
	e.auditable(&buf, "app")
	if len(e.rows) != 1 {
		t.Fatal(e)
	}
	for err, want := range map[error]string{fs.ErrPermission: "permission_denied", context.Canceled: "timeout", errLimit: "unsupported", fs.ErrInvalid: "parse_error"} {
		e := &evidence{}
		e.fail(err)
		if e.issue != want {
			t.Fatal(e.issue)
		}
	}
}
func TestMacBuildInfo(t *testing.T) {
	path := os.Getenv("HOSTBOM_TEST_MACHO")
	if path == "" {
		t.Skip("optional cross-built fixture")
	}
	inv := newInventory()
	inv.binary(path)
	if len(inv["go_build"].rows) == 0 {
		t.Fatal("no Go build info")
	}
}
func TestASAR(t *testing.T) {
	root := t.TempDir()
	payload := `{"name":"demo","version":"2"}`
	header, _ := json.Marshal(asarEntry{Files: map[string]asarEntry{"package.json": {Offset: "0", Size: int64(len(payload))}}})
	l := uint32(len(header))
	var b bytes.Buffer
	binary.Write(&b, binary.LittleEndian, [4]uint32{4, l + 8, l + 4, l})
	b.Write(header)
	b.WriteString(payload)
	fixtureFile(t, root, "app.asar", b.String())
	e := &evidence{}
	e.asar(filepath.Join(root, "app.asar"))
	if len(e.rows) != 1 || e.rows[0].Version != "2" {
		t.Fatal(e)
	}
}
