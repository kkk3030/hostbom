package collector

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"howett.net/plist"
)

func TestFrameworkVersion(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "Demo.framework")
	for _, format := range []int{plist.BinaryFormat, plist.XMLFormat} {
		b, err := plist.Marshal(map[string]string{"CFBundleShortVersionString": "1.2", "CFBundleVersion": "99", "CFBundleIdentifier": "org.demo"}, format)
		if err != nil {
			t.Fatal(err)
		}
		fixtureFile(t, path, "Resources/Info.plist", string(b))
		it := library(path)
		if it.Version != "1.2" || it.Build != "99" || it.BundleID != "org.demo" || it.VersionSource == "" {
			t.Fatal(it)
		}
	}
	b, _ := plist.Marshal(map[string]string{"CFBundleVersion": "12", "CFBundleShortVersionString": "$(MARKETING_VERSION)"}, plist.XMLFormat)
	fixtureFile(t, path, "Resources/Info.plist", string(b))
	if it := library(path); it.Version != "" || it.Build != "12" {
		t.Fatal(it)
	}
}
func TestReceiptVersion(t *testing.T) {
	b, _ := plist.Marshal(map[string]string{"pkgid": "org.demo", "pkg-version": "2.1"}, plist.XMLFormat)
	if receiptVersion(b, "org.demo") != "2.1" || receiptVersion(b, "other") != "" || receiptVersion(nil, "org.demo") != "" {
		t.Fatal("receipt mismatch")
	}
}
func TestDylibVersions(t *testing.T) {
	b := make([]byte, 64)
	for i, n := range []uint32{0xfeedfacf, 0x100000c, 0, 6, 1, 32, 0, 0, 13, 32, 24, 0, 0x020304, 0x10000} {
		binary.LittleEndian.PutUint32(b[i*4:], n)
	}
	copy(b[56:], "Demo")
	path := filepath.Join(t.TempDir(), "Demo.dylib")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	if it := library(path); it.Version != "" || it.MachO != "CpuArm64 LC_ID_DYLIB current=2.3.4 compatibility=1.0.0" {
		t.Fatal(it)
	}
	binary.LittleEndian.PutUint32(b[32:], 12)
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	rows, err := imports(path)
	if err != nil || len(rows) != 1 || rows[0].Version != "" || rows[0].MachO == "" {
		t.Fatal(rows, err)
	}
}
