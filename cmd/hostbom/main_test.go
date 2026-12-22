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
			Platform: model.Platform{OS: "darwin", ScannerArch: "arm64"},
			Coverage: []model.Coverage{{Area: "applications", Status: "not_implemented"}},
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
