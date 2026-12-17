package config

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestPostgresSessionParamsPreserveOrderAndText(t *testing.T) {
	t.Setenv("PGAPPNAME", "service")
	path := writeTemp(t, `
postgres:
  host: h
  user: u
  session_params:
    max_parallel_workers_per_gather: 0
    jit: true
    default_transaction_read_only: on
    application_name: monitor
    Work_Mem: 16MB
    random_page_cost: 1.2
    search_path: "  pg_catalog,public  "
    ext_1.Log_2: 1.20
`)
	cfg, err := LoadAgent(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []SessionParam{
		{"max_parallel_workers_per_gather", "0"},
		{"jit", "true"},
		{"default_transaction_read_only", "on"},
		{"Work_Mem", "16MB"},
		{"random_page_cost", "1.2"},
		{"search_path", "  pg_catalog,public  "},
		{"ext_1.Log_2", "1.20"},
	}
	if got := cfg.Postgres.SessionParams; !slices.Equal(got, want) {
		t.Errorf("session parameters = %q, want %q", got, want)
	}
	if cfg.Postgres.ApplicationName != "monitor" || cfg.Postgres.ConfigFile != path {
		t.Errorf("application = %q, config file = %q, want monitor and %q", cfg.Postgres.ApplicationName, cfg.Postgres.ConfigFile, path)
	}
}

func TestPostgresSessionParamsRejectInvalidSettings(t *testing.T) {
	for _, tt := range []struct {
		name, settings, field string
	}{
		{"legacy name", "application_name: session_secret_name", "postgres.application_name"},
		{"legacy null", "application_name: null", "postgres.application_name"},
		{"legacy and nested", "application_name: session_secret_name\n  session_params: {application_name: other}", "postgres.application_name"},
		{"unknown outer field", "session_parms: {work_mem: session_secret_value}", "session_parms"},
		{"null mapping", "session_params: null", "postgres.session_params"},
		{"scalar mapping", "session_params: *credential", "postgres.session_params"},
		{"list mapping", "session_params: [session_secret_value]", "postgres.session_params"},
		{"duplicate name", "session_params: {jit: on, jit: session_secret_value}", "postgres.session_params.jit"},
		{"duplicate mixed case", "session_params: {work_mem: 1MB, Work_Mem: session_secret_value}", "postgres.session_params.Work_Mem"},
		{"duplicate application", "session_params: {application_name: session_secret_name, APPLICATION_NAME: x}", "postgres.session_params.APPLICATION_NAME"},
		{"empty name", "session_params: {'': session_secret_value}", "postgres.session_params"},
		{"non-string name", "session_params: {true: session_secret_value}", "postgres.session_params"},
		{"nonliteral name", "session_params: {*credential : session_secret_value}", "postgres.session_params"},
		{"unsafe name", "session_params: {'session_secret name': session_secret_value}", "postgres.session_params"},
		{"leading digit", "session_params: {2work_mem: session_secret_value}", "postgres.session_params"},
		{"trailing dot", "session_params: {ext.: session_secret_value}", "postgres.session_params"},
		{"empty part", "session_params: {ext..key: session_secret_value}", "postgres.session_params"},
		{"bad second part", "session_params: {ext.1key: session_secret_value}", "postgres.session_params"},
		{"null application", "session_params: {application_name: null}", "postgres.session_params.application_name"},
		{"boolean application", "session_params: {application_name: true}", "postgres.session_params.application_name"},
		{"integer application", "session_params: {application_name: 42}", "postgres.session_params.application_name"},
		{"null value", "session_params: {jit: ~}", "postgres.session_params.jit"},
		{"NUL value", `session_params: {ext.setting: "session_secret\0value"}`, "postgres.session_params.ext.setting"},
		{"sequence value", "session_params: {work_mem: [*credential]}", "postgres.session_params.work_mem"},
		{"nested value", "session_params: {jit: {session_secret_key: *credential}}", "postgres.session_params.jit"},
		{"timestamp value", "session_params: {jit: 2026-01-01}", "postgres.session_params.jit"},
		{"malformed boolean", "session_params: {jit: !!bool session_secret_value}", "postgres.session_params.jit"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, "postgres:\n  host: h\n  user: u\n  password: &credential session_secret_password\n  "+tt.settings+"\n")
			_, err := LoadAgent(path)
			if err == nil {
				t.Fatalf("accepted invalid %s", tt.field)
			}
			if strings.Contains(err.Error(), "session_secret") {
				t.Fatal("diagnostic included a private value or unsafe name")
			}
			if !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("error = %q, want file %q and field %s", err, path, tt.field)
			}
			if tt.field == "postgres.application_name" && !strings.Contains(err.Error(), "postgres.session_params.application_name") {
				t.Errorf("error = %q, want migration target", err)
			}
		})
	}
}

func TestPostgresSessionParamsRedactUnterminatedValue(t *testing.T) {
	path := writeTemp(t, `
postgres:
  host: h
  user: u
  session_params:
    work_mem: "private_unterminated
`)
	_, err := LoadAgent(path)
	if err == nil {
		t.Fatal("accepted an unterminated session parameter value")
	}
	if strings.Contains(err.Error(), "private_") {
		t.Fatal("parse error disclosed a session parameter value")
	}
	if !strings.Contains(err.Error(), strconv.Quote(path)) {
		t.Errorf("parse error = %q, want file %q", err, path)
	}
}

func TestShippedPostgresSessionParams(t *testing.T) {
	t.Setenv("PGAPPNAME", "environment fallback")
	t.Setenv("YAMA_LOG_LEVEL", "")
	want := []SessionParam{
		{"max_parallel_workers_per_gather", "0"},
		{"default_transaction_read_only", "on"},
	}
	for _, path := range []string{"../../configs/config.yaml.example", "../../sandbox/config.yaml", "../../sandbox/config_uat.yaml"} {
		t.Run(path, func(t *testing.T) {
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Postgres.ApplicationName != "yama monitoring" {
				t.Error("expected explicit application name yama monitoring")
			}
			if !slices.Equal(cfg.Postgres.SessionParams, want) {
				t.Errorf("expected exactly the active settings %q", want)
			}
		})
	}
}
