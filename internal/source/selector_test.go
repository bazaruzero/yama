package source

import (
	"strings"
	"testing"
)

func TestSourceSelectorValidation(t *testing.T) {
	id := strings.Repeat("a1", 32)
	for _, tc := range []struct {
		name    string
		query   string
		present bool
		invalid bool
	}{
		{name: "absent", query: "from=%zz&to=bad;value&Source=ignored"},
		{name: "valid", query: "source=" + id, present: true},
		{name: "encoded key and value", query: "%73ource=%61" + id[1:], present: true},
		{name: "unrelated query error", query: "other=%zz&source=" + id, present: true},
		{name: "empty", query: "source=", present: true, invalid: true},
		{name: "valueless", query: "source", present: true, invalid: true},
		{name: "uppercase", query: "source=" + strings.ToUpper(id), present: true, invalid: true},
		{name: "wrong length", query: "source=" + id[1:], present: true, invalid: true},
		{name: "bad escape", query: "source=%zz", present: true, invalid: true},
		{name: "duplicate", query: "source=" + id + "&source=" + id, present: true, invalid: true},
		{name: "malformed second value", query: "source=" + id + "&%73ource=%zz", present: true, invalid: true},
		{name: "malformed first value", query: "%73ource=%zz&source=" + id, present: true, invalid: true},
		{name: "raw semicolon", query: "source=" + id + ";other=x", present: true, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, present, err := ParseSelector(tc.query)
			if present != tc.present || (err != nil) != tc.invalid {
				t.Fatalf("ParseSelector(%q) = (%q, %t, %v), want present %t and invalid %t",
					tc.query, got, present, err, tc.present, tc.invalid)
			}
			want := ""
			if tc.present && !tc.invalid {
				want = id
			}
			if got != want {
				t.Errorf("selector = %q, want %q", got, want)
			}
		})
	}
}
