package dynamic

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestDynamicKeyValidation(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		valid     bool
	}{
		{name: "exact text", key: " Case / 名\n ", valid: true},
		{name: "byte boundary", key: strings.Repeat("é", 128), valid: true},
		{name: "over byte boundary", key: strings.Repeat("é", 128) + "a"},
		{name: "empty"},
		{name: "whitespace only", key: " \t\u3000\n"},
		{name: "NUL", key: "a\x00b"},
		{name: "invalid UTF-8", key: "a\xffb"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateKey(tc.key); (err == nil) != tc.valid {
				t.Errorf("ValidateKey(%q) = %v, want valid=%v", tc.key, err, tc.valid)
			}
		})
	}
}

func TestDynamicObservationValidation(t *testing.T) {
	boundary := make([]Observation, 257)
	for i := range boundary {
		boundary[i] = Observation{Key: fmt.Sprintf("category-%d", i), Value: float64(i)}
	}
	for _, tc := range []struct {
		name         string
		observations []Observation
		valid        bool
	}{
		{name: "empty", valid: true},
		{name: "exact distinct keys and finite readings", observations: []Observation{{"A", 0}, {"a", -1}, {" a ", math.MaxFloat64}}, valid: true},
		{name: "row boundary", observations: boundary[:256], valid: true},
		{name: "over row boundary", observations: boundary},
		{name: "duplicate exact key", observations: []Observation{{"a", 1}, {"a", 2}}},
		{name: "invalid key", observations: []Observation{{"\u3000", 1}}},
		{name: "NaN", observations: []Observation{{"a", math.NaN()}}},
		{name: "positive infinity", observations: []Observation{{"a", math.Inf(1)}}},
		{name: "negative infinity", observations: []Observation{{"a", math.Inf(-1)}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateObservations(tc.observations); (err == nil) != tc.valid {
				t.Errorf("ValidateObservations(%s) = %v, want valid=%v", tc.name, err, tc.valid)
			}
		})
	}
}

func TestDynamicSnapshotJSON(t *testing.T) {
	snapshot := Snapshot{Timestamp: time.Unix(0, 0).UTC(), ValueType: Gauge, Observations: []Observation{{Key: "CPU", Value: 0}}}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"timestamp":"1970-01-01T00:00:00Z","value_type":"gauge","observations":[{"key":"CPU","value":0}]}`
	if string(encoded) != want {
		t.Errorf("snapshot JSON = %s, want %s", encoded, want)
	}
}

func TestObservationErrorsExcludeKeys(t *testing.T) {
	for _, values := range [][]Observation{
		{{"secret", 1}, {"secret", 2}},
		{{"secret", math.Inf(1)}},
	} {
		if err := ValidateObservations(values); err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("invalid observation diagnostic: %v", err)
		}
	}
}
