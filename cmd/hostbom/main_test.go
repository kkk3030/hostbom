package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/kkk3030/hostbom/internal/model"
)

func TestScan(t *testing.T) {
	var out, stderr bytes.Buffer
	code := run([]string{"scan"}, &out, &stderr, func() model.Snapshot {
		return model.Snapshot{
			SchemaVersion: "0.1",
			Platform:      model.Platform{OS: "darwin", ScannerArch: "arm64"},
			Coverage:      []model.Coverage{{Area: "applications", Status: "not_implemented"}},
		}
	})
	if code != 0 {
		t.Fatalf("scan returned %d: %s", code, stderr.String())
	}

	var got model.Snapshot
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.SchemaVersion != "0.1" || got.Platform.OS != "darwin" {
		t.Fatalf("unexpected snapshot: %+v", got)
	}
	if len(got.Coverage) != 1 || got.Coverage[0].Status != "not_implemented" {
		t.Fatalf("missing coverage: %+v", got.Coverage)
	}
}

func TestUnknownCommand(t *testing.T) {
	var out, stderr bytes.Buffer
	code := run([]string{"unknown"}, &out, &stderr, func() model.Snapshot {
		t.Fatal("collector must not run for unknown command")
		return model.Snapshot{}
	})
	if code == 0 {
		t.Fatal("unknown command succeeded")
	}
}

func TestCheck(t *testing.T) {
	s := model.Snapshot{Platform: model.Platform{OS: "darwin", OSVersion: "15", OSBuild: "test"}, Hardware: &model.Hardware{Model: "Test", MemoryBytes: 1024}, Applications: []model.Application{{Name: "PrivateExample", Version: "1", BundleID: "test.app"}}}
	var out bytes.Buffer
	collect := func() model.Snapshot { return s }
	if run([]string{"check"}, &out, &out, collect) != 0 || bytes.Contains(out.Bytes(), []byte("PrivateExample")) {
		t.Fatal(out.String())
	}
	s.Applications = nil
	if run([]string{"check"}, &out, &out, collect) != 1 {
		t.Fatal("missing applications should fail")
	}
}

func TestBOM(t *testing.T) {
	s := model.Snapshot{Platform: model.Platform{OS: "darwin"}, Applications: []model.Application{{Name: "demo"}, {Name: "demo"}}, Details: map[string][]model.Item{"dns": {{Name: "private"}}}}
	var out bytes.Buffer
	code := run([]string{"cyclonedx"}, &out, &out, func() model.Snapshot { return s })
	var result struct {
		Components []component
		BomFormat  string
	}
	if code != 0 || json.Unmarshal(out.Bytes(), &result) != nil || result.BomFormat != "CycloneDX" || len(result.Components) != 2 || bytes.Contains(out.Bytes(), []byte("private")) {
		t.Fatal(out.String())
	}
}

func TestVersionSummary(t *testing.T) {
	var out, summary bytes.Buffer
	code := run([]string{"scan-report"}, &out, &summary, func() model.Snapshot {
		return model.Snapshot{Details: map[string][]model.Item{"libraries": {
			{Name: "PrivateExample", Version: "1"}, {Version: "2", VersionSource: "filename"}, {Build: "3"}, {MachO: "internal"}, {},
		}}}
	})
	if code != 0 || !json.Valid(out.Bytes()) || bytes.Contains(summary.Bytes(), []byte("PrivateExample")) || !bytes.Contains(summary.Bytes(), []byte("libraries | 5 | 1 | 1 | 1 | 1 | 1")) {
		t.Fatal(summary.String())
	}
}
