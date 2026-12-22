package collector

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/kkk3030/hostbom/internal/model"
)

func collectPackages(ctx context.Context, platform string) ([]model.Package, model.Coverage) {
	if platform != "darwin" {
		return nil, model.Coverage{Area: "packages", Status: "not_implemented"}
	}
	return scanBrew(ctx, "/opt/homebrew", "/usr/local")
}

// Read installed versions directly so scanning cannot trigger a brew update.
func scanBrew(ctx context.Context, prefixes ...string) ([]model.Package, model.Coverage) {
	c := model.Coverage{Area: "packages", Source: "Homebrew Cellar/Caskroom", Status: "unavailable"}
	var packages []model.Package
	partial := false
	for _, prefix := range prefixes {
		for _, store := range []struct{ dir, kind string }{{"Cellar", "formula"}, {"Caskroom", "cask"}} {
			root := filepath.Join(prefix, store.dir)
			entries, err := os.ReadDir(root)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				partial = true
				continue
			}
			c.Status = "collected"
			for _, entry := range entries {
				if ctx.Err() != nil {
					c.Status = "partial"
					return packages, c
				}
				if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
					continue
				}
				versions, err := os.ReadDir(filepath.Join(root, entry.Name()))
				if err != nil {
					partial = true
					continue
				}
				for _, v := range versions {
					if v.IsDir() && !strings.HasPrefix(v.Name(), ".") {
						packages = append(packages, model.Package{Kind: store.kind, Name: entry.Name(), Version: v.Name(), VersionSource: "homebrew_directory"})
					}
				}
			}
		}
	}
	if partial && c.Status == "collected" {
		c.Status = "partial"
	}
	return packages, c
}
