package logname

import (
	"math"
	"strings"
	"testing"
	"time"
)

func TestCompile(t *testing.T) {
	for _, tc := range []struct{ mask, agent string }{
		{DefaultMask, "agent-uat"},
		{"{date}_{agent.name}_{seq}.log", "monitor-5432"},
		{"db.{seq}.{date}.{agent.name}", "db.01"},
	} {
		if _, err := Compile(tc.mask, tc.agent); err != nil {
			t.Errorf("Compile(%q, %q): %v", tc.mask, tc.agent, err)
		}
	}
}

func TestValidBasename(t *testing.T) {
	for _, name := range []string{"yama-prod-2025-01-01-2.log", "2025-01-01_db.01_2", strings.Repeat("a", 252)} {
		if !ValidBasename(name) {
			t.Errorf("rejected plain filename %q", name)
		}
	}
	for _, name := range []string{"", "..", ".hidden", "x.", "a/b", "a\\b", "NUL.log", "x.Gz", "x\n", "x\x00", strings.Repeat("a", 253)} {
		if ValidBasename(name) {
			t.Errorf("accepted unsafe filename %q", name)
		}
	}
}

func TestRejectMask(t *testing.T) {
	for _, mask := range []string{
		"", "{agent.name}-{date}", "{agent.name}-{seq}", "{date}-{seq}",
		DefaultMask + "{date}", DefaultMask + "{seq}", DefaultMask + "{agent.name}",
		DefaultMask + "{secret}", DefaultMask + "}", "{" + DefaultMask,
		"../" + DefaultMask, "dir\\" + DefaultMask, "C:" + DefaultMask,
		"secret\n" + DefaultMask, "a b" + DefaultMask, "*" + DefaultMask,
		"." + DefaultMask, DefaultMask + ".", DefaultMask + ".gz", DefaultMask + ".GZ",
		"NUL." + DefaultMask, "com{seq}.{agent.name}.{date}",
		"{agent.name}{seq}-{date}", "{date}-{seq}{agent.name}",
		"{date}-{agent.name}1{seq}", strings.Repeat("x", 240) + DefaultMask,
	} {
		if _, err := Compile(mask, "db"); err == nil || !strings.Contains(err.Error(), "log.file_mask") || strings.Contains(err.Error(), "secret") {
			t.Errorf("Compile(%q, db) should report log.file_mask safely, got %v", mask, err)
		}
	}
}

func TestRejectMaskThatTurnsAgentIntoPlaceholder(t *testing.T) {
	for _, tc := range []struct{ mask, agent string }{
		{"{s{agent.name}}-{date}-{seq}", "eq"},
		{"{d{agent.name}}-{date}-{seq}", "ate"},
	} {
		if _, err := Compile(tc.mask, tc.agent); err == nil || !strings.Contains(err.Error(), "log.file_mask") {
			t.Errorf("Compile(%q, %q) should reject log.file_mask, got %v", tc.mask, tc.agent, err)
		}
	}
}

func TestRejectAgent(t *testing.T) {
	for _, agent := range []string{
		"", ".", "..", ".hidden", "db.", "a b", "secret\t", "a/b", "a\\b",
		"host:5432", "{seq}", "host*", "con", "Lpt1.log", strings.Repeat("x", 256),
	} {
		if _, err := Compile(DefaultMask, agent); err == nil || !strings.Contains(err.Error(), "agent.name") || strings.Contains(err.Error(), "secret") {
			t.Errorf("Compile(default, %q) should report agent.name safely, got %v", agent, err)
		}
	}
}

func TestRenderAndParse(t *testing.T) {
	for _, tc := range []struct {
		mask string
		key  Key
		want string
	}{
		{DefaultMask, Key{"2026-12-15", 2}, "yama-db.01-2026-12-15-2.log"},
		{"{date}_{agent.name}_{seq}.log", Key{"2024-02-29", 3}, "2024-02-29_db.01_3.log"},
		{"db.{seq}.{date}.{agent.name}", Key{"2025-01-01", math.MaxUint64}, "db.18446744073709551615.2025-01-01.db.01"},
		{"{seq}{date}-{agent.name}", Key{"2025-01-01", 10}, "102025-01-01-db.01"},
	} {
		p, err := Compile(tc.mask, "db.01")
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Render(tc.key); got != tc.want {
			t.Errorf("Render(%v) = %q, want %q", tc.key, got, tc.want)
		}
		for _, suffix := range []string{"", ".gz"} {
			name := tc.want + suffix
			k, gz, ok := p.Parse(name)
			if !ok || k != tc.key || gz != (suffix != "") {
				t.Errorf("Parse(%q) = %v, %v, %v", name, k, gz, ok)
			}
		}
	}
}

func TestParseIgnoresNeighbors(t *testing.T) {
	p, err := Compile(DefaultMask, "db.01")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"", "yama-db.01-", "yama-db.01-2023-02-29-1.log", "yama-db.01-2024-02-30-1.log",
		"yama-db.01-2024-2-09-1.log", "yama-db.01-2024-01-01-0.log",
		"yama-db.01-2024-01-01-01.log", "yama-db.01-2024-01-01-+1.log",
		"yama-db.01-2024-01-01-18446744073709551616.log.gz",
		"other-yama-db.01-2024-01-01-1.log", "yama-dbX01-2024-01-01-1.log",
		"yama-db.011-2024-01-01-1.log", "yama-db.01-prod-2024-01-01-1.log",
		"yama-db.01-2024-01-01-1Xlog", "yama-db.01-2024-01-01-1.log.gz.gz",
		"yama-db.01-2024-01-01-1.log.bak", "yama-db.01-2024-01-01-1.log\n",
	} {
		if _, _, ok := p.Parse(name); ok {
			t.Errorf("unexpected match for %q", name)
		}
	}
}

func TestRenderInvalidKey(t *testing.T) {
	p, err := Compile(DefaultMask, "db")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []Key{{"../", 1}, {"2024-02-30", 1}, {"2024-02-29", 0}} {
		if name := p.Render(k); name != "" {
			t.Errorf("Render(%v) = %q, want empty", k, name)
		}
	}
}

func TestKeyOrder(t *testing.T) {
	a, b, c := Key{"2026-12-15", 2}, Key{"2026-12-15", 10}, Key{"2026-12-16", 1}
	if a.Compare(b) >= 0 || b.Compare(c) >= 0 || c.Compare(a) <= 0 || b.Compare(b) != 0 {
		t.Error("expected UTC date order then numeric sequence")
	}
}

func TestSelect(t *testing.T) {
	p, err := Compile("{date}_{agent.name}_{seq}.log", "db")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 16, 1, 0, 0, 0, time.FixedZone("UTC+3", 3*3600))
	const (
		today = "2026-12-15"
		old   = "2026-12-14_db_90.log"
		two   = "2026-12-15_db_2.log"
		ten   = "2026-12-15_db_10.log"
		high  = "2026-12-15_db_18446744073709551615.log"
	)
	for _, tc := range []struct {
		name     string
		files    []string
		rotation bool
		want     Key
		resume   bool
	}{
		{"empty", nil, true, Key{today, 1}, false},
		{"new day", []string{old, "2026-12-16_db_1.log", "2026-12-15_db2_9.log"}, true, Key{today, 1}, false},
		{"gap", []string{ten, two, old}, true, Key{today, 10}, true},
		{"compressed", []string{two, ten + ".gz"}, true, Key{today, 11}, false},
		{"both plain first", []string{ten, ten + ".gz"}, true, Key{today, 11}, false},
		{"both gzip first", []string{ten + ".gz", ten}, true, Key{today, 11}, false},
		{"older compressed", []string{two + ".gz", ten}, true, Key{today, 10}, true},
		{"maximum plain", []string{high}, true, Key{today, math.MaxUint64}, true},
		{"disabled", []string{old}, false, Key{"2026-12-14", 90}, true},
		{"disabled newest", []string{ten, old}, false, Key{today, 10}, true},
		{"disabled old gzip", []string{old, old + ".gz"}, false, Key{today, 1}, false},
		{"disabled gzip", []string{old, ten + ".gz", two}, false, Key{today, 11}, false},
		{"disabled clock rollback", []string{ten, "2026-12-16_db_1.log.gz"}, false, Key{today, 11}, false},
		{"unrelated overflow", []string{"2026-12-14_db_18446744073709551616.log", "2026-12-15_db2_18446744073709551616.log", two}, true, Key{today, 2}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			k, resume, err := p.Select(tc.files, now, tc.rotation)
			if err != nil || k != tc.want || resume != tc.resume {
				t.Errorf("Select = %v, %v, %v, want %v, %v, nil", k, resume, err, tc.want, tc.resume)
			}
		})
	}
}

func TestSequenceOverflow(t *testing.T) {
	p, err := Compile(DefaultMask, "db")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	for _, name := range []string{"yama-db-2026-12-15-18446744073709551615.log.gz", "yama-db-2026-12-15-18446744073709551616.log"} {
		if _, _, err := p.Select([]string{name, "yama-db-2026-12-15-1.log"}, now, true); err == nil {
			t.Errorf("Select silently reused a gap below %q", name)
		}
	}
	k := Key{"2026-12-15", math.MaxUint64}
	if _, err := k.Next(); err == nil {
		t.Error("Next did not report sequence overflow")
	}
}
