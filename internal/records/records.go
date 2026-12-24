// Package records defines the versioned text payload shared by group collectors
// and records panels.
package records

import (
	"encoding/json/v2"
	"errors"
	"math"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
)

const (
	format   = "yama.records.v1"
	maxBytes = 64 << 10
	maxRows  = 256
)

// Snapshot is one complete observation with its own ordered schema.
type Snapshot struct {
	Format string  `json:"format"`
	Key    string  `json:"key"`
	Fields []Field `json:"fields"`
	Rows   [][]any `json:"rows"`
}

// Field describes one column in display order.
type Field struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// ValidateSchema checks an ordered records declaration and returns its key index.
func ValidateSchema(key string, fields []Field) (int, error) {
	if len(fields) == 0 || len(fields) > 32 {
		return -1, errors.New("fields must contain 1 to 32 entries")
	}
	keyIndex := -1
	seen := make(map[string]bool, len(fields))
	for i, f := range fields {
		if dynamic.ValidateKey(f.Name) != nil || seen[f.Name] {
			return -1, errors.New("fields must have unique nonblank names of at most 256 UTF-8 bytes without NUL")
		}
		seen[f.Name] = true
		if f.Type != "text" && f.Type != "number" {
			return -1, errors.New("fields must map names to text or number")
		}
		if f.Name == key && f.Type == "text" {
			keyIndex = i
		}
	}
	if keyIndex < 0 {
		return -1, errors.New("record_key must name a text field")
	}
	return keyIndex, nil
}

func (s Snapshot) validRow(row []any, key int) bool {
	if len(row) != len(s.Fields) {
		return false
	}
	for i, field := range s.Fields {
		if field.Type == "text" {
			v, ok := row[i].(string)
			if !ok || !utf8.ValidString(v) || strings.IndexByte(v, 0) >= 0 {
				return false
			}
		} else {
			v, ok := row[i].(float64)
			if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
				return false
			}
		}
	}
	return dynamic.ValidateKey(row[key].(string)) == nil
}

// Encode orders pgx JSONB objects by exact key and emits a stable text point.
func Encode(key string, fields []Field, raw any) (string, error) {
	index, err := ValidateSchema(key, fields)
	if err != nil {
		return "", err
	}
	objects, ok := raw.([]any)
	if !ok || objects == nil || len(objects) > maxRows {
		return "", errors.New("expected a JSONB array of up to 256 records")
	}
	s := Snapshot{Format: format, Key: key, Fields: fields, Rows: make([][]any, len(objects))}
	for i, item := range objects {
		object, ok := item.(map[string]any)
		if !ok || len(object) != len(fields) {
			return "", errors.New("records must match declared fields")
		}
		row := make([]any, len(fields))
		for j, f := range fields {
			row[j] = object[f.Name]
		}
		if !s.validRow(row, index) {
			return "", errors.New("invalid records key or field value")
		}
		s.Rows[i] = row
	}
	slices.SortFunc(s.Rows, func(a, b []any) int { return strings.Compare(a[index].(string), b[index].(string)) })
	if !s.ordered(index) {
		return "", errors.New("duplicate records key")
	}
	value, err := json.Marshal(s)
	if err != nil || len(value) > maxBytes {
		return "", errors.New("records snapshot exceeds 64 KiB")
	}
	return string(value), nil
}

func (s Snapshot) ordered(key int) bool {
	for i := 1; i < len(s.Rows); i++ {
		if s.Rows[i-1][key].(string) >= s.Rows[i][key].(string) {
			return false
		}
	}
	return true
}

// Decode accepts a complete, ordered envelope. Never repair, reorder or
// expose a partial snapshot from an untrusted response.
func Decode(value string) (*Snapshot, error) {
	var s Snapshot
	if len(value) > maxBytes || json.Unmarshal([]byte(value), &s, json.RejectUnknownMembers(true)) != nil ||
		s.Format != format || s.Rows == nil || len(s.Rows) > maxRows {
		return nil, errors.New("invalid records envelope")
	}
	index, err := ValidateSchema(s.Key, s.Fields)
	if err != nil {
		return nil, err
	}
	for _, row := range s.Rows {
		if !s.validRow(row, index) {
			return nil, errors.New("invalid records row")
		}
	}
	if !s.ordered(index) {
		return nil, errors.New("records keys must be unique and sorted")
	}
	return &s, nil
}
