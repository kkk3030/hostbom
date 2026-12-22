package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/kkk3030/hostbom/internal/model"
)

type item = model.Item
type report struct {
	ctx context.Context
	s   *model.Snapshot
}

func (r report) record(area, source string, items []item, reason string) {
	status := "collected"
	if reason != "" {
		status = "partial"
		if len(items) == 0 {
			status = "unavailable"
		}
	}
	if len(items) == 0 && reason == "not_detected" {
		status = "not_detected"
		reason = ""
	}
	r.s.Coverage = append(r.s.Coverage, model.Coverage{Area: area, Source: source, Status: status, Reason: reason})
	if len(items) > 0 {
		r.s.Details[area] = items
	}
}
func (r report) run(path string, args ...string) ([]byte, string) {
	ctx, cancel := context.WithTimeout(r.ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"LC_ALL=C", "PATH=/usr/bin:/bin:/usr/sbin:/sbin"}
	cmd.WaitDelay = time.Second
	b, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, "timeout"
	}
	if err != nil {
		return nil, "command_failed"
	}
	return b, ""
}

func extended(ctx context.Context, s *model.Snapshot, project string) {
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	s.Details = make(map[string][]item)
	r := report{ctx, s}
	r.profile()
	r.history()
	r.system()
	r.files()
	r.docker()
	r.expand(project)
}

func (r report) profile() {
	data, reason := r.run("/usr/sbin/system_profiler", "-json", "SPHardwareDataType", "SPDisplaysDataType", "SPStorageDataType", "SPNVMeDataType", "SPUSBDataType")
	r.parseProfile(data, reason)
}
func (r report) parseProfile(data []byte, reason string) {
	var profiles map[string][]map[string]any
	if reason == "" && json.Unmarshal(data, &profiles) != nil {
		reason = "invalid_output"
	}
	for _, p := range []struct{ area, key, fields string }{
		{"cpu", "SPHardwareDataType", "chip_type cpu_type number_processors total_number_cores packages l2_cache l3_cache"},
		{"firmware", "SPHardwareDataType", "system_firmware_version boot_rom_version os_loader_version smc_version_system"},
		{"gpu", "SPDisplaysDataType", "sppci_model spdisplays_vendor sppci_cores spdisplays_vram spdisplays_vram_shared spdisplays_metal"},
		{"storage", "SPStorageDataType", "size_in_bytes free_space_in_bytes file_system physical_drive.medium_type physical_drive.protocol physical_drive.device_name"},
		{"nvme", "SPNVMeDataType", "device_model revision size_in_bytes link_width link_speed smart_status"},
		{"usb", "SPUSBDataType", "vendor_id product_id bcd_device speed"},
	} {
		var items []item
		var visit func(map[string]any)
		visit = func(m map[string]any) {
			if r.ctx.Err() != nil {
				return
			}
			var props []string
			for _, key := range strings.Fields(p.fields) {
				var v any = m
				for _, part := range strings.Split(key, ".") {
					obj, _ := v.(map[string]any)
					v = obj[part]
				}
				switch x := v.(type) {
				case string:
					if x != "" && !strings.Contains(x, "/Users/") {
						props = append(props, key+"="+x)
					}
				case float64:
					props = append(props, fmt.Sprintf("%s=%.0f", key, x))
				}
			}
			if len(props) > 0 {
				items = append(items, item{Name: p.area, Value: strings.Join(props, ", ")})
			}
			children, _ := m["_items"].([]any)
			for _, ch := range children {
				if child, ok := ch.(map[string]any); ok {
					visit(child)
				}
			}
		}
		for _, m := range profiles[p.key] {
			visit(m)
		}
		why := reason
		if len(items) == 0 && why == "" {
			why = "no_matching_fields"
		}
		r.record(p.area, "system_profiler", items, why)
	}
}

func (r report) system() {
	var interfaces []item
	list, err := net.Interfaces()
	for _, i := range list {
		interfaces = append(interfaces, item{Name: i.Name, Value: fmt.Sprintf("MTU=%d %s", i.MTU, i.Flags)})
	}
	reason := ""
	if err != nil {
		reason = "interface_error"
	}
	r.record("interfaces", "net.Interfaces", interfaces, reason)
	for _, q := range []struct{ area, cmd, pattern string }{
		{"receipts", "/usr/sbin/pkgutil --pkgs", `^([\w.+-]+)$`},
		{"services", "/bin/launchctl list", `^([0-9-]+)\s+-?\d+\s+([\w.+-]+)$`},
		{"kernel_extensions", "/usr/bin/kmutil showloaded", `\s([\w-]+\.[\w.-]+)\s+\(([^)]+)\)`},
		{"system_extensions", "/usr/bin/systemextensionsctl list", `\s([\w-]+\.[\w.-]+)\s+\(([^)]+)\)`},
		{"dns", "/usr/sbin/scutil --dns", `nameserver\[\d+\]\s*:\s*([0-9a-fA-F:.]+)`},
		{"sip", "/usr/bin/csrutil status", `(?i)status: (enabled|disabled|unknown)`},
		{"filevault", "/usr/bin/fdesetup status", `FileVault is (On|Off)`},
		{"firewall", "/usr/libexec/ApplicationFirewall/socketfilterfw --getglobalstate", `(?i)firewall is (enabled|disabled)`},
		{"gatekeeper", "/usr/sbin/spctl --status", `assessments (enabled|disabled)`},
	} {
		args := strings.Fields(q.cmd)
		b, why := r.run(args[0], args[1:]...)
		re := regexp.MustCompile(q.pattern)
		var items []item
		for _, line := range strings.Split(string(b), "\n") {
			match := re.FindStringSubmatch(strings.TrimSpace(line))
			if match == nil {
				continue
			}
			it := item{Name: match[1]}
			if q.area == "services" {
				it.Name = match[2]
				it.Value = "loaded"
				if match[1] != "-" {
					it.Value = "running"
				}
			} else if len(match) > 2 {
				it.Version = match[2]
			}
			items = append(items, it)
		}
		if why == "" && len(items) == 0 {
			why = "no_matching_output"
		}
		if q.area == "receipts" && len(items) > 0 {
			why = r.receipts(items)
		}
		r.record(q.area, q.cmd, items, why)
	}
}

func (r report) history() {
	b, why := r.run("/usr/sbin/system_profiler", "-json", "SPInstallHistoryDataType")
	var p struct {
		Rows []struct {
			Name    string `json:"_name"`
			Version string `json:"install_version"`
			Date    string `json:"install_date"`
		} `json:"SPInstallHistoryDataType"`
	}
	if why == "" && (json.Unmarshal(b, &p) != nil || p.Rows == nil) {
		why = "invalid_output"
	}
	var items []item
	for _, row := range p.Rows {
		if row.Name == "" || strings.Contains(row.Name, "/") {
			why = "skipped_entries"
			continue
		}
		items = append(items, item{Name: row.Name, Version: row.Version, Value: row.Date})
	}
	r.record("install_history", "system_profiler", items, why)
}
