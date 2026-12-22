package collector

import (
	"context"
	"encoding/json"
	"github.com/kkk3030/hostbom/internal/model"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSelectedMetadata(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "package.json")
	if err := os.WriteFile(path, []byte(`{"name":"demo","version":"1.2","token":"private"}`), 0600); err != nil {
		t.Fatal(err)
	}
	it, ok := metadata(path)
	if !ok || it.Name != "demo" || it.Version != "1.2" {
		t.Fatal(it)
	}
	s := model.Snapshot{Details: map[string][]item{}}
	r := report{context.Background(), &s}
	r.record("npm", "fixture", []item{it}, "selected_paths_only")
	r.record("java", "fixture", nil, "timeout")
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), "private") || s.Coverage[0].Status != "partial" || s.Coverage[1].Status != "unavailable" {
		t.Fatal(string(b))
	}
}
func TestCancelledSystem(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := model.Snapshot{Details: map[string][]item{}}
	r := report{ctx, &s}
	r.profile()
	for _, c := range s.Coverage {
		if c.Reason != "timeout" {
			t.Fatal(c)
		}
	}
}

func TestProfileAllowlist(t *testing.T) {
	s := model.Snapshot{Details: map[string][]item{}}
	r := report{context.Background(), &s}
	r.parseProfile([]byte(`{"SPHardwareDataType":[{"chip_type":"Demo","serial_number":"private","boot_rom_version":"2"}],"SPUSBDataType":[{"_items":[{"vendor_id":"demo","_name":"private"}]}],"SPStorageDataType":[{"_name":"private","size_in_bytes":12345}]}`), "")
	b, _ := json.Marshal(s)
	if strings.Contains(string(b), "private") || len(s.Details["cpu"]) != 1 || len(s.Details["usb"]) != 1 || len(s.Details["firmware"]) != 1 || len(s.Details["storage"]) != 1 {
		t.Fatal(string(b))
	}
}
