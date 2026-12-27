package selfmon

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHousekeepingColumns(t *testing.T) {
	want := strings.Fields("badger_other hk_check_ms hk_rotation_ms hk_freed_age hk_freed_size hk_freed_both hk_active hk_closed hk_pending hk_retention_days hk_history_days hk_limit hk_target")
	for i, name := range want {
		if got := int(SeriesID(name)); got != 73+i {
			t.Errorf("column %s = %d, want %d", name, got, 73+i)
		}
	}
}

func TestHousekeepingStatusJSON(t *testing.T) {
	var status Status
	for _, tc := range []struct{ data, want string }{
		{`{}`, ""},
		{`{"housekeeping":{"enabled":false}}`, `"housekeeping":{"enabled":false}`},
		{`{"housekeeping":{"enabled":true,"freed_bytes":0}}`, `"freed_bytes":0`},
	} {
		status = Status{}
		if err := json.Unmarshal([]byte(tc.data), &status); err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(status)
		if err != nil || strings.Contains(string(b), "housekeeping") != (tc.want != "") || !strings.Contains(string(b), tc.want) {
			t.Errorf("status %s: unexpected response %s, %v", tc.data, b, err)
		}
	}
}
