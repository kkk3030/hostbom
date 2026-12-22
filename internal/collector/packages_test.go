package collector

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanBrew(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	if _, c := scanBrew(ctx, root); c.Status != "unavailable" {
		t.Fatal(c)
	}
	for _, d := range []string{"Cellar/demo/1", "Cellar/demo/2", "Caskroom/editor/.metadata", "Caskroom/editor/3"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	p, c := scanBrew(ctx, root)
	if c.Status != "collected" || len(p) != 3 || p[0].Kind != "formula" || p[1].Version != "2" || p[2].Kind != "cask" || p[2].Name != "editor" {
		t.Fatal(p, c)
	}
}
