package yama

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/config"
	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/records"
	webconfig "github.com/bazaruzero/yama/internal/web/config"
)

func TestGroupedSandbox(t *testing.T) {
	t.Chdir("sandbox")
	ui, err := webconfig.LoadSystem("webui.yaml")
	if err != nil {
		t.Fatal(err)
	}
	panels, err := webconfig.LoadAgentGraphs(ui, "webui.yaml", "graphs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ agent, path, child string }{
		{"agent-prod", "config.yaml", "yama-sandbox"},
		{"agent-uat", "config_uat.yaml", "yama-agent-uat"},
	} {
		t.Run(tt.agent, func(t *testing.T) {
			agent, metrics, err := config.Load(tt.path, "metrics.yaml", nil)
			if err != nil {
				t.Fatal(err)
			}
			wantPath, err := filepath.Abs(filepath.Join("data", tt.child))
			if err != nil || agent.StorageDir() != wantPath {
				t.Errorf("storage path %q, want %q (%v)", agent.StorageDir(), wantPath, err)
			}
			checkExamplePolicy(t, agent)
			if tt.agent == "agent-prod" {
				checkSQLExamples(t, agent, metrics)
			}
			job := checkGroupExample(t, metrics, "postgres_activity", map[string]config.MetricType{
				"connection_utilization": config.MetricTypeGauge,
				"sessions_by_state":      config.MetricTypeMulti,
				"sessions_by_user":       config.MetricTypeDynamic,
				"wait_event_types":       config.MetricTypeMulti,
				"wait_events":            config.MetricTypeDynamic,
				"autovacuum_workers":     config.MetricTypeMulti,
			})
			input := regexp.MustCompile(`(?is)\bas\s+materialized\s*\(.*?\bfrom\s+pg_catalog\.pg_stat_activity\b`)
			if job.QueryFile() != "activity.sql" || !input.MatchString(job.Query) {
				t.Error("activity.sql must materialize the activity input")
			}
			reads := 0
			for _, metric := range metrics.Metrics {
				if selected, ok := metric.ForVersion(17); ok && metric.IsEnabled() {
					reads += strings.Count(strings.ToLower(selected.Query), "pg_stat_activity")
				}
			}
			if reads != 1 {
				t.Errorf("enabled queries read pg_stat_activity %d times, want one", reads)
			}

			seen := checkPanelSources(t, metrics, panels[tt.agent])
			want := []string{"connection_utilization", "autovacuum_workers.current", "autovacuum_workers.max", "dead_tuples"}
			if tt.agent == "agent-prod" {
				os := agent.OSMetrics
				if !os.HostInfo || !os.CPU || !os.Memory || !os.Network || !os.IO || os.Interval != 5*time.Second {
					t.Errorf("expected all OS groups at 5s in the primary sandbox, got %+v", os)
				}
				checkOSPanels(t, panels[tt.agent], true)
				checkWALPanels(t, panels[tt.agent], true)
				want = append(want, "server_role", "server_version", "transactions.total",
					"sessions_by_state.active", "sessions_by_user", "wait_events")
			} else {
				if agent.OSMetrics.Enabled() || slices.ContainsFunc(panels[tt.agent], func(g webconfig.Graph) bool { return g.OS }) {
					t.Error("UAT should remain SQL-only")
				}
				override, err := webconfig.LoadGraphs("graphs_uat.yaml")
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(panels[tt.agent], override.Graphs) {
					t.Error("UAT dashboard does not match graphs_uat.yaml")
				}
			}
			for _, name := range want {
				if !seen[name] {
					t.Errorf("no panel for %s", name)
				}
			}
		})
	}
}

func checkExamplePolicy(t *testing.T, agent *config.AgentConfig) {
	t.Helper()
	want := config.HousekeepingConfig{Enabled: true, Retention: 720 * time.Hour, RetentionMaxSize: 1_000_000_000, CheckInterval: 5 * time.Minute}
	if agent.Housekeeping != want {
		t.Errorf("housekeeping %+v, want %+v", agent.Housekeeping, want)
	}
}

func TestGroupedTemplates(t *testing.T) {
	const agent = "configs/config.yaml.example"
	cfg, defaults, err := config.Load(agent, "configs/metrics.yaml.example", nil)
	if err != nil {
		t.Fatal(err)
	}
	checkExamplePolicy(t, cfg)
	if cfg.OSMetrics.Enabled() {
		t.Error("the agent template must leave OS sampling disabled")
	}
	template, err := webconfig.LoadGraphs("configs/graphs.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	checkOSPanels(t, template.Graphs, false)
	checkWALPanels(t, template.Graphs, false)
	if g := template.Graphs[len(template.Graphs)-1]; g.Name != "Connectivity" || g.Category != "Activity" {
		t.Errorf("expected Connectivity under Activity after OS, got %q under %q", g.Name, g.Category)
	}
	if len(defaults.Metrics) != 1 || defaults.Metrics[0].Name != "select_1" || !defaults.Metrics[0].IsEnabled() {
		t.Fatal("the default template should enable only select_1")
	}
	for _, major := range []int{1, 12, 17, 18} {
		if job, ok := defaults.Metrics[0].ForVersion(major); !ok || job.Query != "SELECT 1" || job.Role != config.RoleAny {
			t.Errorf("missing unrestricted SELECT 1 for PostgreSQL %d", major)
		}
	}
	metrics := enabledMetricExamples(t)
	checkSQLExamples(t, cfg, metrics)
	if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
		_, older := m.ForVersion(11)
		job, ok := m.ForVersion(12)
		return m.Name == "pg_stat_statements" && ok && !older && slices.Equal(job.Extensions, []string{"pg_stat_statements"}) &&
			job.Interval.Duration == 5*time.Minute && job.QueryFile() == "pg_stat_statements.sql" && strings.TrimSpace(job.Query) != "" &&
			len(job.Outputs) == 3 && job.Outputs[0].Name == "statement_entries" && job.Outputs[0].Type == config.MetricTypeGauge
	}) {
		t.Error("missing guarded statement group with its own interval and SQL file")
	}
	for name, database := range map[string]string{"sales_tables": "sales", "warehouse_tables": "warehouse"} {
		if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
			job, ok := m.ForVersion(17)
			return ok && job.Name == name && job.Database == database && job.Type == config.MetricTypeGauge &&
				job.QueryFile() == "pg_stat_user_tables.sql" && strings.TrimSpace(job.Query) == "SELECT count(*) FROM pg_catalog.pg_stat_user_tables"
		}) {
			t.Errorf("missing shared SQL example for %s", name)
		}
	}
	i := slices.IndexFunc(metrics.Metrics, func(m config.Metric) bool { return m.Name == "active_sessions" })
	if i < 0 {
		t.Fatal("missing active_sessions template")
	}
	if _, ok := metrics.Metrics[i].ForVersion(9); ok {
		t.Error("active_sessions uses backend_type and must exclude PostgreSQL 9")
	}
	if m, ok := metrics.Metrics[i].ForVersion(10); !ok || m.Query == "" {
		t.Error("missing active_sessions SQL for PostgreSQL 10")
	}
	checkGroupExample(t, metrics, "postgres_activity", map[string]config.MetricType{
		"wait_event_types": config.MetricTypeMulti,
		"wait_events":      config.MetricTypeDynamic,
	})
	graphs, err := webconfig.LoadGraphs(enableExampleItems(t, "graphs"))
	if err != nil {
		t.Fatal(err)
	}
	checkOSPanels(t, graphs.Graphs, true)
	checkWALPanels(t, graphs.Graphs, true)
	checkDurationExample(t, metrics, graphs.Graphs)
	checkAutomaticComparisons(t, metrics, graphs.Graphs)
	if !checkPanelSources(t, metrics, graphs.Graphs)["wait_events"] {
		t.Error("no panel for wait_events")
	}
	checkOmissionExamples(t, metrics, graphs.Graphs)
	checkTableRankingExample(t, metrics, graphs.Graphs)
	checkAvailabilityExamples(t, metrics, graphs.Graphs)
	checkDerivedExamples(t, graphs.Graphs)
	checkByteExamples(t, metrics, graphs.Graphs)
	if !slices.ContainsFunc(graphs.Graphs, func(g webconfig.Graph) bool {
		return g.Family == "temp_bytes_by_database" && g.Rate &&
			len(g.Thresholds) == 1 && g.Thresholds[0].Value == 1_000_000
	}) {
		t.Error("temporary throughput warning must remain at 1,000,000 B/s")
	}
	checkTransactionRateExample(t, metrics, graphs.Graphs)
	checkXIDThresholdExample(t, metrics, graphs.Graphs)
	if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
		job, ok := m.ForVersion(12)
		return m.Name == "deadlocks" && ok && job.Type == config.MetricTypeCounter && job.Query == "SELECT sum(deadlocks) FROM pg_catalog.pg_stat_database"
	}) {
		t.Error("missing or incorrect deadlocks counter for PostgreSQL 12")
	}
	if !slices.ContainsFunc(graphs.Graphs, func(g webconfig.Graph) bool {
		return g.Name == "Deadlocks" && g.Category == "Databases & Workload" && slices.Equal(g.Metric, []string{"deadlocks"}) &&
			g.ColumnChart && g.Delta && !g.Rate && g.AggregateOnly && g.Unit == "events per interval"
	}) {
		t.Error("missing Deadlocks fallback with a stored aggregate warning")
	}
}

func TestPostgresTemplate(t *testing.T) {
	t.Chdir("template")
	agent, metrics, err := config.Load("config.yaml.example", "metrics.yaml", nil)
	if err != nil {
		t.Fatal(err)
	}
	pg := agent.Postgres
	if pg.Host != "localhost" || pg.Port != 5432 || pg.Database != "postgres" || pg.User != "yama" ||
		pg.InlinePassword || agent.SQLDir != "./sql" || agent.API.Listen != "127.0.0.1:19260" {
		t.Error("expected portable local settings without an inline password")
	}
	checkExamplePolicy(t, agent)
	ui, err := webconfig.LoadSystem("webui.yaml")
	if err != nil {
		t.Fatal(err)
	}
	panels, err := webconfig.LoadAgentGraphs(ui, "webui.yaml", "graphs.yaml")
	if err != nil {
		t.Fatal(err)
	}
	target := ui.Agents["agent-example"]
	if target.Host != "127.0.0.1" || target.Port != 19260 || ui.UI.Listen != "127.0.0.1:19269" {
		t.Error("expected a loopback dashboard connected to the example agent")
	}
	if len(metrics.Metrics) != 2 {
		t.Fatalf("got %d Workload jobs, want two", len(metrics.Metrics))
	}
	for _, m := range metrics.Metrics {
		_, older := m.ForVersion(11)
		job, ok := m.ForVersion(12)
		if older || !ok || job.QueryFile() != m.Name+".sql" {
			t.Errorf("expected %s.sql for PostgreSQL 12+", m.Name)
		}
		if job.Interval.Duration != 0 || job.QueryTimeout.Duration != 0 {
			t.Errorf("%s should inherit the collector interval and query timeout", m.Name)
		}
	}
	stats := checkGroupExample(t, metrics, "pg_stat_database", map[string]config.MetricType{
		"transactions":             config.MetricTypeMulti,
		"transactions_by_database": config.MetricTypeDynamic,
		"stats_omitted":            config.MetricTypeGauge,
		"database_stats_reset":     config.MetricTypeDynamic,
	}, "stats_omitted", "database_stats_reset")
	if !slices.ContainsFunc(stats.Outputs, func(out config.MetricOutput) bool {
		return out.Name == "transactions_by_database" && out.MemberLimit == 256 && out.OmittedMetric == "stats_omitted"
	}) {
		t.Error("expected a 256-database limit with omission reporting")
	}
	activity := checkGroupExample(t, metrics, "pg_stat_activity", map[string]config.MetricType{
		"wait_event_types": config.MetricTypeMulti,
		"wait_events":      config.MetricTypeDynamic,
	})
	if slices.ContainsFunc(activity.Outputs, func(out config.MetricOutput) bool {
		return out.MemberLimit != 0 || out.OmittedMetric != ""
	}) {
		t.Error("the activity query should report every observed wait event")
	}

	graphs := panels["agent-example"]
	want := []string{"Transaction Rate Total", "Transaction Rate by Database", "Wait Event Types", "Wait Events"}
	if len(graphs) != len(want) {
		t.Fatalf("got %d Workload graphs, want %d", len(graphs), len(want))
	}
	for i, g := range graphs {
		if g.Category != "Workload" || g.Name != want[i] {
			t.Errorf("graph %d is %q under %q, want %q under Workload", i, g.Name, g.Category, want[i])
		}
	}
	checkPanelSources(t, metrics, graphs)
	total, databases, types, events := graphs[0], graphs[1], graphs[2], graphs[3]
	if !slices.Equal(total.Metric, []string{"transactions.total", "transactions.commits", "transactions.rollbacks"}) ||
		!total.Rate || !total.AggregateOnly || total.StackedArea || total.ColumnChart || total.Unit != "tx/s" {
		t.Error("expected three independent transaction rate lines")
	}
	if databases.Family != "transactions_by_database" || !databases.FamilyLines || !databases.Rate || !databases.IdentityKeys ||
		databases.ResetFamily != "database_stats_reset" || databases.OmittedMetric != "stats_omitted" || databases.Unit != "tx/s" {
		t.Error("expected reset-aware transaction rates by database")
	}
	if !types.StackedArea || events.Family != "wait_events" || events.SmoothingMissing != "zero" ||
		events.OmittedMetric != "" || types.Unit != "sessions" || events.Unit != "sessions" {
		t.Error("expected matching wait type and event areas in sessions")
	}
	wantTypes := []string{"CPU", "IO", "Lock", "LWLock", "BufferPin", "Buffer", "Activity",
		"Extension", "Client", "IPC", "Timeout", "InjectionPoint", "Other"}
	if len(types.Metric) != len(wantTypes) || events.StackGroups == nil || len(events.StackGroups.Categories) != len(wantTypes) {
		t.Fatalf("expected %d wait types and matching event color groups", len(wantTypes))
	}
	for i, kind := range wantTypes {
		name := "wait_event_types." + kind
		group := events.StackGroups.Categories[i]
		if types.Metric[i] != name || group.Name != kind || group.ColorHex == "" || group.ColorHex != types.MetricColors[name] {
			t.Errorf("wait type %s should supply the name and color of event group %d", kind, i)
		}
	}
}

func checkAutomaticComparisons(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return g.Family == "temp_bytes_by_database" && !g.FamilyLines && !g.ColumnChart && !g.SumMembers &&
			g.Rate && g.IdentityKeys && g.ResetFamily == "database_stats_reset" && g.OmittedMetric == "stats_omitted" &&
			g.Derived != nil && g.Derived.AutoByteStep == 1024 && g.Unit == "B/s"
	}) {
		t.Error("missing IEC area for temporary file throughput by database")
	}
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return slices.Equal(g.Metric, []string{"checkpoint_ms.write_ms", "checkpoint_ms.sync_ms"}) &&
			!g.ColumnChart && !g.StackedArea && g.Rate && g.Unit == "ms/s" &&
			g.Derived != nil && g.Derived.AutoDurationUnit == time.Millisecond
	}) {
		t.Error("missing automatic checkpoint rate comparison")
	}
	for _, version := range []int{12, 16, 17, 18} {
		if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
			if m.Name != "checkpoint_ms" || !m.IsEnabled() {
				return false
			}
			job, ok := m.ForVersion(version)
			_, older := m.ForVersion(11)
			query := "SELECT checkpoint_write_time AS write_ms, checkpoint_sync_time AS sync_ms FROM pg_catalog.pg_stat_bgwriter"
			if version >= 17 {
				query = "SELECT write_time AS write_ms, sync_time AS sync_ms FROM pg_catalog.pg_stat_checkpointer"
			}
			return !older && ok && job.Type == config.MetricTypeMulti && job.Role == config.RoleAny &&
				job.Columns["write_ms"] == config.MetricTypeCounter && job.Columns["sync_ms"] == config.MetricTypeCounter &&
				strings.Join(strings.Fields(job.Query), " ") == query
		}) {
			t.Errorf("missing paired checkpoint counters for PostgreSQL %d", version)
		}
	}
}

func checkDurationExample(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	const name = "checkpoint_write_time_ms"
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return slices.Equal(g.Metric, []string{name}) && g.Rate && g.Unit == "ms/s" &&
			g.Derived != nil && g.Derived.AutoDurationUnit == time.Millisecond
	}) {
		t.Error("missing automatic checkpoint duration rate")
	}
	i := slices.IndexFunc(metrics.Metrics, func(m config.Metric) bool { return m.Name == name && m.IsEnabled() })
	if i < 0 {
		t.Fatal("missing optional checkpoint counter")
	}
	counter := metrics.Metrics[i]
	if _, ok := counter.ForVersion(11); ok {
		t.Error("the checkpoint counter should require PostgreSQL 12+")
	}
	for _, major := range []int{12, 16, 17, 18} {
		want := "SELECT checkpoint_write_time FROM pg_catalog.pg_stat_bgwriter"
		if major >= 17 {
			want = "SELECT write_time FROM pg_catalog.pg_stat_checkpointer"
		}
		if job, ok := counter.ForVersion(major); !ok || job.Role != config.RoleAny || job.Type != config.MetricTypeCounter || job.Query != want {
			t.Errorf("missing or incorrect checkpoint counter for PostgreSQL %d", major)
		}
	}
}

func checkByteExamples(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	groups := make(map[string]config.Metric)
	for _, m := range metrics.Metrics {
		if job, ok := m.ForVersion(12); ok && m.IsEnabled() && m.Type == config.MetricTypeGroup {
			groups[job.Name] = job
		}
	}
	checkByteQueries(t, groups["pg_database_size"], groups["pg_stat_database"])
	for _, tc := range []struct {
		group, family, omitted, status string
		kind                           dynamic.ValueType
		unit                           string
	}{
		{"pg_database_size", "database_size_bytes", "size_omitted", "database_size_status", dynamic.Gauge, "B"},
		{"pg_stat_database", "temp_bytes_by_database", "stats_omitted", "", dynamic.Counter, "B/s"},
	} {
		if !slices.ContainsFunc(groups[tc.group].Outputs, func(out config.MetricOutput) bool {
			return out.Name == tc.family && out.Type == config.MetricTypeDynamic && out.ValueType == tc.kind &&
				!out.ChangesOnly && out.MemberLimit == 256 && out.OmittedMetric == tc.omitted && out.StatusMetric == tc.status
		}) {
			t.Errorf("missing bounded %s output in %s", tc.family, tc.group)
		}
		if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
			rate := tc.kind == dynamic.Counter
			return g.Family == tc.family && g.FamilyLines && g.OmittedMetric == tc.omitted && g.StatusMetric == tc.status &&
				g.Derived != nil && g.Derived.AutoByteStep == 1024 && g.Unit == tc.unit &&
				g.Derived.Precision != nil && *g.Derived.Precision == 2 && g.Rate == rate && g.SumMembers == rate &&
				(!rate || g.IdentityKeys && g.ResetFamily == "database_stats_reset")
		}) {
			t.Errorf("missing automatic IEC %s panel for %s", tc.unit, tc.family)
		}
	}
}

func checkByteQueries(t *testing.T, sizes, stats config.Metric) {
	t.Helper()
	// The offline checker cannot infer units from numeric SQL expressions.
	sizeSQL := strings.ToLower(strings.Join(strings.Fields(sizes.Query), " "))
	if strings.Count(sizeSQL, "pg_database_size(") != 1 || !strings.Contains(sizeSQL, "pg_database_size(oid) end as bytes") ||
		!strings.Contains(sizeSQL, "jsonb_object_agg(database_name, bytes)") || !strings.Contains(sizeSQL, " as database_size_bytes,") {
		t.Error("expected one size measurement in raw bytes per selected database")
	}
	statsSQL := strings.ToLower(strings.Join(strings.Fields(stats.Query), " "))
	if !strings.Contains(statsSQL, "jsonb_object_agg(member_key, temp_bytes)") || !strings.Contains(statsSQL, " as temp_bytes_by_database,") {
		t.Error("expected raw temporary bytes by database")
	}
	// The file query prefilters eligible databases. The inline query keeps
	// other rows for checksums and filters the total separately.
	total := "sum(temp_bytes) as temp_bytes,"
	if stats.QueryFile() == "" {
		total = "sum(temp_bytes) filter (where eligible), 0) as temp_bytes,"
	}
	if !strings.Contains(statsSQL, total) || !slices.ContainsFunc(stats.Outputs, func(out config.MetricOutput) bool {
		return out.Name == "temp_bytes" && out.Type == config.MetricTypeCounter && !out.ChangesOnly
	}) {
		t.Error("missing independent temporary byte counter for all eligible databases")
	}
}

func TestVacuumRecordsExample(t *testing.T) {
	cfg := enabledMetricExamples(t)
	fields := []records.Field{
		{Name: "operation", Type: "text"}, {Name: "phase", Type: "text"},
		{Name: "total", Type: "number"}, {Name: "scanned", Type: "number"},
	}
	if !slices.ContainsFunc(cfg.Metrics, func(job config.Metric) bool {
		_, older := job.ForVersion(11)
		m, ok := job.ForVersion(12)
		if older || !ok || !m.IsEnabled() || m.Type != config.MetricTypeGroup || m.Name != "pg_stat_progress_vacuum" || len(m.Outputs) != 1 {
			return false
		}
		out := m.Outputs[0]
		return out.Type == config.MetricTypeRecords && out.RecordKey == "operation" && out.Name == "vacuum_progress" && out.ChangesOnly && slices.Equal(out.Fields, fields)
	}) {
		t.Error("missing PostgreSQL 12+ vacuum progress group with ordered fields")
	}
	panels, err := webconfig.LoadGraphs(enableExampleItems(t, "graphs"))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(panels.Graphs, func(g webconfig.Graph) bool {
		return g.Name == "Vacuum Progress" && g.Table && g.Records && slices.Equal(g.Metric, []string{"vacuum_progress"})
	}) {
		t.Error("missing Vacuum Progress panel")
	}
}

func checkOmissionExamples(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	expected := map[string]string{
		"transactions_by_database": "stats_omitted",
		"deadlocks_by_database":    "stats_omitted",
		"hits_by_database":         "stats_omitted",
		"reads_by_database":        "stats_omitted",
		"temp_bytes_by_database":   "stats_omitted",
		"checksum_failures":        "checksum_omitted",
		"database_size_bytes":      "size_omitted",
		"xid_age_by_database":      "age_omitted",
		"table_live_rows":          "table_rows_omitted",
	}
	for _, g := range panels {
		if g.OmittedMetric != expected[g.Family] {
			t.Errorf("%s references %q, want %q", g.Name, g.OmittedMetric, expected[g.Family])
		}
	}
	for _, m := range metrics.Metrics {
		job, ok := m.ForVersion(12)
		if !ok || !job.IsEnabled() {
			continue
		}
		for _, out := range job.Outputs {
			if count, ok := expected[out.Name]; ok {
				if out.MemberLimit != 256 || out.OmittedMetric != count {
					t.Errorf("missing bounded selection for %s with %s", out.Name, count)
				}
				delete(expected, out.Name)
			} else if out.OmittedMetric != "" {
				t.Errorf("unexpected omission binding for %s", out.Name)
			}
		}
	}
	if len(expected) != 0 {
		t.Errorf("missing bounded examples %v", expected)
	}
}

func checkTableRankingExample(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return g.Family == "table_live_rows" && g.IdentityKeys && g.FamilyLines && g.Unit == "rows" &&
			g.Rank != nil && g.Rank.Limit == 5 && g.Rank.By == "max" && g.Rank.Contains == ""
	}) {
		t.Error("missing ranked live row estimates by table")
	}
	if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
		_, older := m.ForVersion(11)
		job, ok := m.ForVersion(12)
		return m.Name == "pg_stat_user_tables" && m.Type == config.MetricTypeGroup && !older && ok &&
			len(job.Outputs) == 2 && job.Outputs[0].Name == "table_live_rows" && job.Outputs[0].ValueType == dynamic.Gauge &&
			!job.Outputs[0].ChangesOnly && job.Outputs[1].Name == "table_rows_omitted" && job.Outputs[1].ChangesOnly
	}) {
		t.Error("missing PostgreSQL 12+ table family with change-filtered omission count")
	}
}

func checkAvailabilityExamples(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	for _, tc := range []struct {
		job, family, status string
		kind                dynamic.ValueType
	}{
		{"pg_database_size", "database_size_bytes", "database_size_status", dynamic.Gauge},
		{"pg_stat_database", "checksum_failures", "checksum_status", dynamic.Counter},
		{"pg_stat_statements", "statement_frequency", "statement_status", dynamic.Gauge},
	} {
		if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
			return g.Family == tc.family && g.StatusMetric == tc.status && g.FamilyLines
		}) {
			t.Errorf("missing status panel for %s", tc.family)
		}
		if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
			job, ok := m.ForVersion(12)
			if !ok || m.Name != tc.job || m.Type != config.MetricTypeGroup || tc.job == "pg_database_size" && m.Interval.Duration != 5*time.Minute {
				return false
			}
			return slices.ContainsFunc(job.Outputs, func(out config.MetricOutput) bool {
				return out.Name == tc.family && out.ValueType == tc.kind && out.StatusMetric == tc.status && !out.ChangesOnly
			}) && slices.ContainsFunc(job.Outputs, func(out config.MetricOutput) bool {
				return out.Name == tc.status && out.Type == config.MetricTypeText && out.ChangesOnly
			})
		}) {
			t.Errorf("missing paired history for %s", tc.family)
		}
	}
}

func checkXIDThresholdExample(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	const family, freeze, failsafe = "xid_age_by_database", "autovacuum_freeze_max_age", "effective_vacuum_failsafe_age"
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return g.Family == family && g.FamilyLines && g.Unit == "XIDs" && len(g.Thresholds) == 3 &&
			g.Thresholds[0].Metric == freeze && g.Thresholds[1].Metric == failsafe && g.Thresholds[2].Value == 2147483647
	}) {
		t.Error("missing XID age chart with two settings and a literal wraparound boundary")
	}
	if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
		job, ok := m.ForVersion(12)
		return ok && job.Type == config.MetricTypeGroup && job.Interval.Duration == time.Minute && len(job.Outputs) == 3 &&
			job.Outputs[0].Name == family && job.Outputs[0].ValueType == dynamic.Gauge && !job.Outputs[0].ChangesOnly &&
			job.Outputs[1].Name == freeze && job.Outputs[1].Type == config.MetricTypeGauge && job.Outputs[1].ChangesOnly
	}) {
		t.Error("missing grouped database ages and change-filtered freeze gauge")
	}
	if !slices.ContainsFunc(metrics.Metrics, func(m config.Metric) bool {
		_, old := m.ForVersion(13)
		job, ok := m.ForVersion(14)
		return m.Name == failsafe && !old && ok && job.Type == config.MetricTypeGauge && job.ChangesOnly && job.Interval.Duration == time.Minute
	}) {
		t.Error("missing optional PostgreSQL 14+ failsafe gauge")
	}
}

func checkDerivedExamples(t *testing.T, panels []webconfig.Graph) {
	t.Helper()
	for _, tc := range []struct {
		input, denominator, unit string
		total, rate              bool
		lookback                 time.Duration
	}{
		{"database_stats.rollbacks", "database_stats.commits", "%", false, false, 0},
		{"hits_by_database", "reads_by_database", "%", true, false, 0},
		{"temp_bytes_by_database", "", "B", false, false, 0},
		{"active_sessions", "", "sessions/h", false, false, 2 * time.Hour},
	} {
		if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
			d := g.Derived
			return d != nil && (g.Family == tc.input || slices.Equal(g.Metric, []string{tc.input})) &&
				(tc.unit != "B" || d.AutoByteStep == 1024 && g.IdentityKeys && g.FamilyLines) &&
				d.Denominator == tc.denominator && d.SumInputs == (tc.denominator != "") &&
				g.Unit == tc.unit && d.Lookback == tc.lookback && g.Rate == tc.rate && g.SumMembers == tc.total &&
				(!tc.total || g.IdentityKeys && g.ResetFamily == "database_stats_reset")
		}) {
			t.Errorf("missing derived %s chart for %s", tc.unit, tc.input)
		}
	}
}

func checkTransactionRateExample(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) {
	t.Helper()
	const family, events, resets = "transactions_by_database", "deadlocks_by_database", "database_stats_reset"
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return g.Family == family && g.ResetFamily == resets && g.IdentityKeys && g.Rate && !g.FamilyLines && !g.ColumnChart && g.Unit == "tx/s"
	}) {
		t.Error("missing per-database transaction rate area with reset detection")
	}
	if !slices.ContainsFunc(panels, func(g webconfig.Graph) bool {
		return g.Family == events && g.ResetFamily == resets && g.IdentityKeys && g.SumMembers && g.Delta &&
			g.ColumnChart && g.Unit == "events per interval"
	}) {
		t.Error("missing deadlock totals from compatible per-database changes")
	}
	for _, m := range metrics.Metrics {
		if m.Name != "pg_stat_database" || !m.IsEnabled() || m.Type != config.MetricTypeGroup {
			continue
		}
		job, ok := m.ForVersion(12)
		want := map[string]dynamic.ValueType{family: dynamic.Counter, events: dynamic.Counter, resets: dynamic.Gauge,
			"hits_by_database": dynamic.Counter, "reads_by_database": dynamic.Counter, "temp_bytes_by_database": dynamic.Counter}
		if _, older := m.ForVersion(11); older || !ok || len(job.Outputs) != len(want)+6 ||
			!slices.ContainsFunc(job.Outputs, func(out config.MetricOutput) bool {
				return out.Name == "transactions_total" && out.Type == config.MetricTypeCounter && !out.ChangesOnly
			}) {
			t.Fatal("expected per-database outputs, transaction and byte totals, two counts and the checksum pair for PostgreSQL 12+")
		}
		for _, out := range job.Outputs {
			if kind, ok := want[out.Name]; ok && (out.Type != config.MetricTypeDynamic || out.ValueType != kind || out.ChangesOnly != (out.Name == resets)) {
				t.Errorf("unexpected pg_stat_database output %+v", out)
			}
			alias := regexp.MustCompile(`(?i)\bas\s+` + regexp.QuoteMeta(out.Name) + `\b`)
			if len(alias.FindAllString(job.Query, -1)) != 1 {
				t.Errorf("pg_stat_database query must return alias %q exactly once", out.Name)
			}
		}
		return
	}
	t.Error("missing enabled pg_stat_database group")
}

func checkSQLExamples(t *testing.T, agent *config.AgentConfig, metrics *config.MetricsConfig) {
	t.Helper()
	if got := agent.Storage.CompressionMethod; got != "zstd-1" {
		t.Errorf("storage.compression_method = %q, want zstd-1", got)
	}
	jobs := make(map[string]config.Metric)
	for _, m := range metrics.Metrics {
		if !m.IsEnabled() || !m.HasVariants() {
			t.Errorf("%s needs enabled pg_version examples", m.Name)
		}
		if m.Name != "current_wal_lsn" && m.Name != "wal_replay_pause_requested" && m.Role != config.RoleAny {
			t.Errorf("%s should work on both roles", m.Name)
		}
		jobs[m.Name] = m
	}
	for _, tt := range []struct {
		name  string
		major int
		role  config.MetricRole
		kind  config.MetricType
		query string
	}{
		{"current_wal_lsn", 10, config.RoleMaster, config.MetricTypeText, "SELECT pg_catalog.pg_current_wal_lsn()::text"},
		{"wal_replay_pause_requested", 10, config.RoleReplica, config.MetricTypeGauge, "SELECT pg_catalog.pg_is_wal_replay_paused()::int"},
	} {
		m, ok := jobs[tt.name].ForVersion(tt.major)
		if !ok || m.Role != tt.role || m.Type != tt.kind || m.Query != tt.query {
			t.Errorf("missing or incorrect %s for PostgreSQL %d", tt.name, tt.major)
		}
	}
	for name, minVersion := range map[string]int{"current_wal_lsn": 10, "wal_replay_pause_requested": 10, "postgres_activity": 12} {
		if _, ok := jobs[name].ForVersion(minVersion - 1); ok {
			t.Errorf("%s should require PostgreSQL %d+", name, minVersion)
		}
	}
}

func TestGroupInAgentTemplate(t *testing.T) {
	const agent = "configs/config.yaml.example"
	data, err := os.ReadFile(agent)
	if err != nil {
		t.Fatal(err)
	}
	// Copy the commented metrics document to a separate file as instructed.
	_, snippet, found := strings.Cut(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n# metrics:\n")
	if !found {
		t.Fatal("missing metrics.yaml example in agent template")
	}
	snippet, _, _ = strings.Cut(snippet, "\n\n")
	path := writeExample(t, "metrics", strings.ReplaceAll("metrics:\n"+snippet, "\n# ", "\n"))
	_, metrics, err := config.Load(agent, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	checkGroupExample(t, metrics, "client_activity", map[string]config.MetricType{
		"client_sessions": config.MetricTypeGauge,
		"active_clients":  config.MetricTypeGauge,
	})
}

// The two optional database jobs share a file under the sample SQL directory.
func enabledMetricExamples(t *testing.T) *config.MetricsConfig {
	t.Helper()
	data, err := os.ReadFile("configs/config.yaml.example")
	if err != nil {
		t.Fatal(err)
	}
	agent := writeExample(t, "config", string(data)+"\nsql_dir: ./configs/sql\n")
	_, metrics, err := config.Load(agent, enableExampleItems(t, "metrics"), nil)
	if err != nil {
		t.Fatal(err)
	}
	return metrics
}

// Follow the templates' instructions to enable each optional list item.
func enableExampleItems(t *testing.T, name string) string {
	t.Helper()
	return uncommentItems(t, "configs/"+name+".yaml.example")
}

func uncommentItems(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	inItem := false
	for i, line := range lines {
		inItem = strings.HasPrefix(line, "  # - name: ") || (inItem && strings.HasPrefix(line, "  #   "))
		if inItem {
			lines[i] = strings.Replace(line, "# ", "", 1)
		}
	}
	return writeExample(t, "enabled", strings.Join(lines, "\n"))
}

func writeExample(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name+".yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkGroupExample(t *testing.T, metrics *config.MetricsConfig, name string, want map[string]config.MetricType, changesOnly ...string) config.Metric {
	t.Helper()
	for _, m := range metrics.Metrics {
		if m.Name != name || !m.IsEnabled() || m.Type != config.MetricTypeGroup {
			continue
		}
		m, ok := m.ForVersion(12)
		if !ok {
			t.Fatalf("missing %s query for PostgreSQL 12", name)
		}
		if len(m.Outputs) != len(want) {
			t.Errorf("%s has %d outputs, want %d", name, len(m.Outputs), len(want))
		}
		for _, out := range m.Outputs {
			if out.Type != want[out.Name] || out.ChangesOnly != slices.Contains(changesOnly, out.Name) {
				t.Errorf("unexpected group output %+v", out)
			}
			alias := regexp.MustCompile(`(?i)\bas\s+` + regexp.QuoteMeta(out.Name) + `\b`)
			if len(alias.FindAllString(m.Query, -1)) != 1 {
				t.Errorf("%s query must return alias %q exactly once", name, out.Name)
			}
		}
		return m
	}
	t.Fatalf("missing enabled group %q", name)
	return config.Metric{}
}

func checkOSPanels(t *testing.T, panels []webconfig.Graph, serverState bool) {
	t.Helper()
	if serverState {
		if len(panels) == 0 || panels[0].Name != "Server State" || !panels[0].Table || !panels[0].Ungrouped {
			t.Fatal("expected ungrouped Server State first")
		}
		panels = panels[1:]
	}
	if len(panels) == 0 || panels[0].Category != "OS" {
		t.Fatal("expected OS as first category")
	}
	var osPanels []webconfig.Graph
	for _, panel := range panels {
		if panel.Ungrouped || panel.Category == "" || panel.Category == "Default" || panel.OS != (panel.Category == "OS") {
			t.Errorf("unexpected source or category for %q", panel.Name)
		}
		if panel.OS {
			osPanels = append(osPanels, panel)
		}
	}
	want := []struct{ name, metrics, family string }{
		{"Host Information", "host.fqdn host.ip_addresses host.os host.kernel host.boot_time host.cpu host.memory", ""},
		{"CPU Utilization", "cpu.total cpu.user cpu.nice cpu.system cpu.iowait cpu.irq cpu.softirq cpu.steal", ""},
		{"Load Average", "load.avg1 load.avg5 load.avg15 load.cpu_count", ""},
		{"Memory Utilization", "memory.utilization", ""},
		{"Memory Usage", "memory.total memory.used memory.available memory.free memory.cached memory.buffers", ""},
		{"Memory Writeback", "memory.dirty memory.writeback", ""},
		{"Swap Usage", "swap.total swap.used swap.free", ""},
		{"Swap Activity", "swap.in swap.out", ""},
		{"Network Interface Traffic", "", "network.traffic"},
		{"Network Interface Packets", "", "network.packets"},
		{"Network Interface Errors/Drops", "", "network.errors_drops"},
		{"IO Latency", "", "io.latency"},
		{"IOPS", "", "io.iops"},
		{"IO Traffic", "", "io.traffic"},
		{"IO Utilization", "", "io.utilization"},
	}
	if len(osPanels) != len(want) {
		t.Fatalf("found %d OS panels, want %d", len(osPanels), len(want))
	}
	help := make(map[string]bool)
	for i, panel := range osPanels {
		w := want[i]
		if panel.Name != w.name || !slices.Equal(panel.Metric, strings.Fields(w.metrics)) || panel.Family != w.family {
			t.Errorf("OS panel %d has name %q, metrics %v, family %q, want %+v", i, panel.Name, panel.Metric, panel.Family, w)
		}
		if panel.Table != (i == 0) || panel.StackedArea || panel.FamilyLines != (w.family != "") {
			t.Errorf("incorrect display mode for %q", panel.Name)
		}
		description := strings.TrimSpace(panel.Description)
		if description == "" || help[description] {
			t.Errorf("missing or repeated help for %q", panel.Name)
		}
		help[description] = true
	}
	table := osPanels[0]
	var labels []string
	for _, name := range table.Metric {
		labels = append(labels, table.MetricLabels[name])
	}
	if !slices.Equal(labels, []string{"FQDN", "IP Addresses", "Operating System", "Kernel Version", "System Boot Time", "CPU", "Memory"}) {
		t.Errorf("unexpected host table labels %v", labels)
	}
}

func checkWALPanels(t *testing.T, panels []webconfig.Graph, enabled bool) {
	t.Helper()
	for _, want := range []struct {
		metric string
		table  bool
		rate   bool
		unit   string
	}{
		{metric: "current_wal_lsn", table: true},
		{metric: "wal_replay_pause_requested"},
		{metric: "checkpoint_write_time_ms", rate: true, unit: "ms/s"},
	} {
		count := 0
		for _, panel := range panels {
			if !slices.Contains(panel.Metric, want.metric) {
				continue
			}
			count++
			if panel.Category != "WAL and Checkpoints" || panel.OS || len(panel.Metric) != 1 ||
				panel.Table != want.table || panel.Rate != want.rate || panel.Unit != want.unit {
				t.Errorf("incorrect panel for %s: %+v", want.metric, panel)
			}
			if panel.Description == "" || (want.table && panel.MetricLabels[want.metric] == "") {
				t.Errorf("missing help or table label for %s", want.metric)
			}
		}
		if (enabled && count != 1) || (!enabled && count != 0) {
			t.Errorf("found %d panels for %s (enabled=%v)", count, want.metric, enabled)
		}
	}
}

func checkPanelSources(t *testing.T, metrics *config.MetricsConfig, panels []webconfig.Graph) map[string]bool {
	t.Helper()
	series := make(map[string]config.MetricType)
	add := func(name string, kind config.MetricType, columns map[string]config.MetricType) {
		if kind == config.MetricTypeMulti {
			for column, typ := range columns {
				series[name+"."+column] = typ
			}
		} else {
			series[name] = kind
		}
	}
	for _, m := range metrics.Metrics {
		if !m.IsEnabled() {
			continue
		}
		if m.Type != config.MetricTypeGroup {
			add(m.Name, m.Type, m.Columns)
		}
		for _, out := range m.Outputs {
			add(out.Name, out.Type, out.Columns)
		}
	}
	seen := make(map[string]bool)
	for _, panel := range panels {
		if panel.OS {
			continue
		}
		for _, threshold := range panel.Thresholds {
			if name := threshold.Metric; name != "" && series[name] != config.MetricTypeGauge {
				t.Errorf("%s requires a gauge for threshold %q", panel.Name, name)
			}
		}
		if panel.Derived != nil && panel.Derived.Denominator != "" {
			want := config.MetricTypeCounter
			if panel.Family != "" {
				want = config.MetricTypeDynamic
			}
			if name := panel.Derived.Denominator; series[name] != want {
				t.Errorf("%s references incompatible ratio denominator %q", panel.Name, name)
			}
		}
		for _, name := range panel.Metric {
			kind := series[name]
			if kind == "" || kind == config.MetricTypeDynamic || (panel.InputType() != "" && string(kind) != panel.InputType()) {
				t.Errorf("%s references incompatible metric %q (%s)", panel.Name, name, kind)
			}
			seen[name] = true
		}
		if family := panel.Family; family != "" {
			if series[family] != config.MetricTypeDynamic {
				t.Errorf("%s references unknown family %q", panel.Name, family)
			}
			seen[family] = true
		}
		if panel.Family == "wait_events" {
			groups := panel.StackGroups
			lock := webconfig.StackGroup{Name: "Lock", MetricIndex: 2, ColorHex: "#F72107"}
			if groups == nil || groups.Separator != ":" || !slices.Contains(groups.Categories, lock) {
				t.Errorf("%s does not inherit the Lock color and position for Lock:relation", panel.Name)
			}
		}
	}
	return seen
}
