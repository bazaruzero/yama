package server

import "net/url"

// visibleSeries validates the complete selection against configured names.
// Keeping one entry per configured metric preserves palette identity.
func visibleSeries(q url.Values, panel string, names []string) []bool {
	visible := make([]bool, len(names))
	all := func() []bool {
		for i := range visible {
			visible[i] = true
		}
		return visible
	}
	selection := q["p."+panel+".series"]
	if len(names) < 2 || len(selection) == 0 {
		return all()
	}
	indices := make(map[string]int, len(names))
	for i, name := range names {
		indices[name] = i
	}
	for _, name := range selection {
		i, ok := indices[name]
		if !ok || visible[i] {
			return all()
		}
		visible[i] = true
	}
	return visible
}
