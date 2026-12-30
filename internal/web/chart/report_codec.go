package chart

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/bazaruzero/yama/internal/dynamic"
)

// The dictionary belongs to one independently decodable piece. A key is
// the exact stored string, including the label that was current at that time.
type packedFamily struct {
	Names  []string      `json:",omitempty"`
	Frames []packedFrame `json:",omitempty"`
	Totals []reportTotal `json:",omitempty"`
}

type packedFrame struct {
	Sample   packedSample  `json:",omitzero"`
	Other    *packedSample `json:",omitempty"`
	Reset    bool          `json:",omitempty"`
	Filtered bool          `json:",omitempty"`
	Missing  []int         `json:",omitempty"`
}

type packedSample struct {
	At     time.Time
	Kind   dynamic.ValueType
	Keys   []int
	Values []float64
}

func (h FamilyHistory) MarshalJSON() ([]byte, error) {
	data := packedFamily{Totals: h.Totals}
	ids := make(map[string]int)
	pack := func(s dynamic.Snapshot) packedSample {
		p := packedSample{At: s.Timestamp, Kind: s.ValueType}
		if s.Observations != nil {
			p.Keys = make([]int, len(s.Observations))
			p.Values = make([]float64, len(s.Observations))
		}
		for i, row := range s.Observations {
			id, ok := ids[row.Key]
			if !ok {
				id = len(data.Names)
				ids[row.Key] = id
				data.Names = append(data.Names, row.Key)
			}
			p.Keys[i], p.Values[i] = id, row.Value
		}
		return p
	}
	if h.Frames != nil {
		data.Frames = make([]packedFrame, len(h.Frames))
	}
	for i, f := range h.Frames {
		p := packedFrame{Sample: pack(f.Sample), Reset: f.Reset, Filtered: f.Filtered, Missing: f.Missing}
		if f.Other != nil {
			other := pack(*f.Other)
			p.Other = &other
		}
		data.Frames[i] = p
	}
	return json.Marshal(data)
}

func (h *FamilyHistory) UnmarshalJSON(raw []byte) error {
	var data packedFamily
	if err := json.Unmarshal(raw, &data); err != nil {
		return err
	}
	invalid := errors.New("invalid offline family dictionary")
	unpack := func(p packedSample) (dynamic.Snapshot, error) {
		s := dynamic.Snapshot{Timestamp: p.At, ValueType: p.Kind}
		if len(p.Keys) != len(p.Values) {
			return s, invalid
		}
		if p.Keys != nil {
			s.Observations = make([]dynamic.Observation, len(p.Keys))
		}
		for i, id := range p.Keys {
			if id < 0 || id >= len(data.Names) {
				return s, invalid
			}
			s.Observations[i] = dynamic.Observation{Key: data.Names[id], Value: p.Values[i]}
		}
		return s, nil
	}
	out := FamilyHistory{Totals: data.Totals}
	if data.Frames != nil {
		out.Frames = make([]reportFrame, len(data.Frames))
	}
	for i, p := range data.Frames {
		sample, err := unpack(p.Sample)
		if err != nil {
			return err
		}
		f := reportFrame{Sample: sample, Reset: p.Reset, Filtered: p.Filtered, Missing: p.Missing}
		if p.Other != nil {
			other, err := unpack(*p.Other)
			if err != nil {
				return err
			}
			f.Other = &other
		}
		out.Frames[i] = f
	}
	*h = out
	return nil
}
