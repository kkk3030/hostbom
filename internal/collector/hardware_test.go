package collector

import (
	"reflect"
	"testing"

	"github.com/kkk3030/hostbom/internal/model"
)

func TestMacHardware(t *testing.T) {
	for _, tc := range []struct {
		machine, memory, status string
		want                    *model.Hardware
	}{
		{"MacTest1,1", "8589934592", "collected", &model.Hardware{Model: "MacTest1,1", MemoryBytes: 8589934592}},
		{"", "8589934592", "partial", &model.Hardware{MemoryBytes: 8589934592}},
		{"MacTest1,1", "invalid", "partial", &model.Hardware{Model: "MacTest1,1"}},
		{"", "18446744073709551616", "unavailable", nil},
		{"", "", "unavailable", nil},
	} {
		got, c := macHardware(tc.machine, tc.memory)
		if !reflect.DeepEqual(got, tc.want) || c.Status != tc.status {
			t.Errorf("macHardware(%q,%q) = %+v, %+v", tc.machine, tc.memory, got, c)
		}
	}
}
