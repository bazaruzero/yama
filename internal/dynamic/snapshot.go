// Package dynamic defines the shared contract for dynamic metric snapshots.
package dynamic

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxCategoryBytes       = 256
	MaxRows                = 256
	MaxSnapshots           = 100_000
	MaxObservations        = 500_000
	MaxCategories          = 512
	MaxHistoryBytes        = 32 << 20
	MaxConcurrentHistories = 2
)

// ErrRangeLimit identifies a request that exceeds a history budget.
var ErrRangeLimit = errors.New("dynamic history range limit exceeded")

// ValueType is the base type of every observation in a snapshot.
type ValueType string

const (
	Gauge   ValueType = "gauge"
	Counter ValueType = "counter"
)

// Observation is one finite value for an exact category key.
type Observation struct {
	Key   string  `json:"key"`
	Value float64 `json:"value"`
}

// Snapshot is the complete result of one successful collection.
type Snapshot struct {
	Timestamp    time.Time     `json:"timestamp"`
	ValueType    ValueType     `json:"value_type"`
	Observations []Observation `json:"observations"`
}

// ValidOmissionCount accepts only nonnegative integers in the exact range
// shared by stored numeric readings and the dashboard.
func ValidOmissionCount(value float64) bool {
	return value >= 0 && value < 1<<53 && value == math.Trunc(value)
}

// ValidateKey checks a category key without modifying or normalizing it.
func ValidateKey(key string) error {
	switch {
	case len(key) > MaxCategoryBytes:
		return fmt.Errorf("category key exceeds %d bytes", MaxCategoryBytes)
	case !utf8.ValidString(key):
		return errors.New("category key must be valid UTF-8")
	case strings.IndexByte(key, 0) >= 0:
		return errors.New("category key contains NUL")
	case strings.TrimSpace(key) == "":
		return errors.New("category key must contain a non-whitespace character")
	default:
		return nil
	}
}

// ValidateObservations checks an entire collection result, including empty results.
func ValidateObservations(observations []Observation) error {
	if len(observations) > MaxRows {
		return fmt.Errorf("snapshot exceeds %d observations", MaxRows)
	}
	seen := make(map[string]struct{}, len(observations))
	for i, observation := range observations {
		if err := ValidateKey(observation.Key); err != nil {
			return fmt.Errorf("observation %d: %w", i+1, err)
		}
		if _, exists := seen[observation.Key]; exists {
			return fmt.Errorf("observation %d: duplicate category key", i+1)
		}
		if math.IsNaN(observation.Value) || math.IsInf(observation.Value, 0) {
			return fmt.Errorf("observation %d: non-finite value", i+1)
		}
		seen[observation.Key] = struct{}{}
	}
	return nil
}
