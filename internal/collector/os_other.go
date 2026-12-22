//go:build !darwin

package collector

import (
	"context"

	"github.com/kkk3030/hostbom/internal/model"
)

func collectOS(_ context.Context, platform model.Platform) (model.Platform, model.Coverage) {
	return platform, model.Coverage{
		Area: "os", Status: "partial", Source: "Go runtime",
	}
}
