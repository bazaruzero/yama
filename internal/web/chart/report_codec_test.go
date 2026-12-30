package chart

import (
	"bytes"
	"encoding/json"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

func TestReportBlockFamilyDictionary(t *testing.T) {
	start := time.Unix(1_800_000_000, 17).UTC()
	sample := dynamic.Snapshot{Timestamp: start, ValueType: dynamic.Gauge, Observations: []dynamic.Observation{
		{Key: "long repeated key", Value: math.SmallestNonzeroFloat64},
		{Key: "label", Value: math.MaxFloat64},
	}}
	h := FamilyHistory{Frames: []reportFrame{
		{Sample: sample, Reset: true},
		{Sample: sample, Other: &sample, Missing: []int{1}},
		{Other: &sample, Filtered: true},
		{Sample: dynamic.Snapshot{Timestamp: start.Add(time.Second), ValueType: dynamic.Counter, Observations: []dynamic.Observation{}}},
	}, Totals: []reportTotal{{At: start, Valid: true, Value: 1.25, Reset: true}}}
	data, err := json.Marshal(&h)
	if err != nil || bytes.Count(data, []byte("long repeated key")) != 1 {
		t.Fatalf("expected one dictionary entry for the repeated label: %s %v", data, err)
	}
	var got FamilyHistory
	if err := json.Unmarshal(data, &got); err != nil || !reflect.DeepEqual(got, h) {
		t.Fatalf("changed history: %+v %v", got, err)
	}
	for _, broken := range []string{
		`{"Frames":[{"Sample":{"Keys":[1],"Values":[5]}}]}`,
		`{"Frames":[{"Other":{"Keys":[0],"Values":[]}}]}`,
	} {
		if err := json.Unmarshal([]byte(broken), &got); err == nil {
			t.Fatalf("accepted invalid dictionary reference: %s", broken)
		}
	}
}
