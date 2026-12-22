package collector

import (
	"context"
	"runtime"
	"time"

	"github.com/kkk3030/hostbom/internal/model"
)

// Collect obtains the minimum initial inventory without a network request.
func Collect(ctx context.Context, version string) model.Snapshot {
	platform := model.Platform{OS: runtime.GOOS, ScannerArch: runtime.GOARCH}
	platform, osCoverage := collectOS(ctx, platform)

	return model.Snapshot{
		SchemaVersion:  "0.1",
		ScannerVersion: version,
		CollectedAt:    time.Now().UTC().Format(time.RFC3339),
		Platform:       platform,
		Coverage: []model.Coverage{
			osCoverage,
			{Area: "applications", Status: "not_implemented"},
			{Area: "packages", Status: "not_implemented"},
			{Area: "hardware", Status: "not_implemented"},
		},
	}
}
