//go:build darwin

package collector

import (
	"context"
	"os/exec"
	"strings"
	"time"

	"github.com/kkk3030/hostbom/internal/model"
)

func collectOS(ctx context.Context, platform model.Platform) (model.Platform, model.Coverage) {
	platform.OSVersion = swVers(ctx, "-productVersion")
	platform.OSBuild = swVers(ctx, "-buildVersion")

	status := "collected"
	if platform.OSVersion == "" || platform.OSBuild == "" {
		status = "partial"
	}
	return platform, model.Coverage{
		Area: "os", Status: status, Source: "runtime and sw_vers",
	}
}

// Only fixed flags supplied by collectOS are used. No shell is launched.
func swVers(ctx context.Context, flag string) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "/usr/bin/sw_vers", flag).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
