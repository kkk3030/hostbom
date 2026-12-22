package collector

import (
	"context"
	"runtime"
	"time"

	"github.com/kkk3030/hostbom/internal/model"
)

// Collect obtains the minimum initial inventory without a network request.
func Collect(ctx context.Context, version string) model.Snapshot {
	return CollectProject(ctx, version, "")
}

func CollectProject(ctx context.Context, version, project string) model.Snapshot {
	platform := model.Platform{OS: runtime.GOOS, ScannerArch: runtime.GOARCH}
	platform, osCoverage := collectOS(ctx, platform)
	hardware, hardwareCoverage := collectHardware(ctx, platform.OS)
	apps, appCoverage := collectApplications(ctx, platform.OS)
	packages, packageCoverage := collectPackages(ctx, platform.OS)

	s := model.Snapshot{
		SchemaVersion:  "0.4",
		ScannerVersion: version,
		CollectedAt:    time.Now().UTC().Format(time.RFC3339),
		Platform:       platform,
		Hardware:       hardware,
		Applications:   apps,
		Packages:       packages,
		Coverage: []model.Coverage{
			osCoverage,
			appCoverage,
			packageCoverage,
			hardwareCoverage,
		},
	}
	if platform.OS == "darwin" {
		extended(ctx, &s, project)
		labelVersions(s.Details)
	}
	return s
}
