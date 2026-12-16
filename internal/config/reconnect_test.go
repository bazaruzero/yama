package config

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestPostgresReconnectSettings(t *testing.T) {
	for _, tt := range []struct {
		name, settings        string
		timeout, initial, max time.Duration
		jitter                bool
	}{
		{"omitted", "", 5 * time.Second, 2 * time.Second, 30 * time.Second, true},
		{"empty mapping", "reconnect: {}", 5 * time.Second, 2 * time.Second, 30 * time.Second, true},
		{"partial", "reconnect: {initial_delay: 4}", 5 * time.Second, 4 * time.Second, 30 * time.Second, true},
		{"equal limits", "connect_timeout: 125ms\n  reconnect: {max_delay: 2}", 125 * time.Millisecond, 2 * time.Second, 2 * time.Second, true},
		{"explicit", "connect_timeout: 7\n  reconnect: {initial_delay: 250ms, max_delay: 2s, jitter: false}", 7 * time.Second, 250 * time.Millisecond, 2 * time.Second, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, "postgres:\n  host: h\n  user: u\n  "+tt.settings+"\ncollector: {interval: 1s, query_timeout: 1s}\n")
			cfg, err := LoadAgent(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := cfg.Postgres.ConnectTimeout.Duration; got != tt.timeout {
				t.Errorf("connect timeout = %v, want %v", got, tt.timeout)
			}
			want := ReconnectConfig{InitialDelay: Duration{tt.initial}, MaxDelay: Duration{tt.max}, Jitter: tt.jitter}
			if got := cfg.Postgres.Reconnect; got != want {
				t.Errorf("reconnect = %+v, want %+v", got, want)
			}
			if cfg.Collector.QueryTimeout.Duration != time.Second {
				t.Errorf("query timeout = %v, want 1s", cfg.Collector.QueryTimeout)
			}
		})
	}
}

func TestPostgresReconnectRejectsInvalidSettings(t *testing.T) {
	for _, tt := range []struct {
		name, settings, field string
	}{
		{"null timeout", "connect_timeout: null", "postgres.connect_timeout"},
		{"zero timeout", "connect_timeout: 0", "postgres.connect_timeout"},
		{"negative timeout", "connect_timeout: -1s", "postgres.connect_timeout"},
		{"overflow seconds", "connect_timeout: 18446744074", "postgres.connect_timeout"},
		{"float seconds", "connect_timeout: 1.5", "postgres.connect_timeout"},
		{"quoted seconds", "connect_timeout: '5'", "postgres.connect_timeout"},
		{"malformed duration", "connect_timeout: *credential", "postgres.connect_timeout"},
		{"unknown key", "connect_timout: *credential", "connect_timout"},
		{"null reconnect", "reconnect: null", "postgres.reconnect"},
		{"sequence reconnect", "reconnect: [*credential]", "postgres.reconnect"},
		{"unknown nested key", "reconnect: {jittr: *credential}", "postgres.reconnect.jittr"},
		{"duplicate key", "reconnect: {jitter: true, jitter: false}", "postgres.reconnect.jitter"},
		{"null initial", "reconnect: {initial_delay: null}", "postgres.reconnect.initial_delay"},
		{"zero initial", "reconnect: {initial_delay: 0s}", "postgres.reconnect.initial_delay"},
		{"negative initial", "reconnect: {initial_delay: -1}", "postgres.reconnect.initial_delay"},
		{"initial above default max", "reconnect: {initial_delay: 31s}", "postgres.reconnect.initial_delay"},
		{"null max", "reconnect: {max_delay: null}", "postgres.reconnect.max_delay"},
		{"overflow duration", "reconnect: {max_delay: 9223372037s}", "postgres.reconnect.max_delay"},
		{"reversed limits", "reconnect: {initial_delay: 3, max_delay: 2}", "postgres.reconnect.max_delay"},
		{"below default initial", "reconnect: {max_delay: 1s}", "postgres.reconnect.max_delay"},
		{"null jitter", "reconnect: {jitter: null}", "postgres.reconnect.jitter"},
		{"string jitter", "reconnect: {jitter: 'false'}", "postgres.reconnect.jitter"},
		{"integer jitter", "reconnect: {jitter: 1}", "postgres.reconnect.jitter"},
		{"legacy boolean", "reconnect: {jitter: yes}", "postgres.reconnect.jitter"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, "postgres:\n  host: h\n  user: u\n  password: &credential private_password\n  "+tt.settings+"\n")
			_, err := LoadAgent(path)
			if err == nil {
				t.Fatalf("accepted invalid %s", tt.field)
			}
			if strings.Contains(err.Error(), "private_password") {
				t.Fatal("error disclosed the password")
			}
			if !strings.Contains(err.Error(), strconv.Quote(path)) || !strings.Contains(err.Error(), tt.field) {
				t.Errorf("error = %q, want file %q and field %s", err, path, tt.field)
			}
		})
	}
}
