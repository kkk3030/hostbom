package collector

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/kkk3030/hostbom/internal/model"
)

func collectHardware(ctx context.Context, osName string) (*model.Hardware, model.Coverage) {
	if osName != "darwin" {
		return nil, model.Coverage{Area: "hardware", Status: "not_implemented"}
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	read := func(key string) string {
		out, err := exec.CommandContext(ctx, "/usr/sbin/sysctl", "-n", key).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	return macHardware(read("hw.model"), read("hw.memsize"))
}

func macHardware(machine, memory string) (*model.Hardware, model.Coverage) {
	coverage := model.Coverage{Area: "hardware", Source: "sysctl", Status: "partial"}
	size, err := strconv.ParseUint(memory, 10, 64)
	if err != nil {
		size = 0
	}
	if machine == "" && size == 0 {
		coverage.Status = "unavailable"
		return nil, coverage
	}
	if machine != "" && size > 0 {
		coverage.Status = "collected"
	}
	return &model.Hardware{Model: machine, MemoryBytes: size}, coverage
}
