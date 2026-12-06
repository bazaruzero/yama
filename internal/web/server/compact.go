package server

import "net/url"

func compactMode(q url.Values, name string) bool {
	values := q["p."+name+".compact"]
	return len(values) == 1 && values[0] == "1"
}
