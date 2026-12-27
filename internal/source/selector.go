package source

import (
	"errors"
	"net/url"
	"strings"
)

// IDHeader identifies the source of a metric response or a source conflict.
const IDHeader = "Yama-Source-ID"

// ParseSelector reads the optional source ID from a raw URL query. It counts
// each decoded source key even if its value could not be parsed by url.Values.
func ParseSelector(rawQuery string) (id string, present bool, err error) {
	for part := range strings.SplitSeq(rawQuery, "&") {
		key, value, _ := strings.Cut(part, "=")
		key, err := url.QueryUnescape(key)
		if err != nil || key != "source" {
			continue
		}
		if present {
			return "", true, errors.New("source parameter must appear only once")
		}
		present = true
		id, err = url.QueryUnescape(value)
		if err != nil || !ValidID(id) {
			return "", true, errors.New("invalid source parameter: expected 64 lowercase hexadecimal characters")
		}
	}
	return id, present, nil
}
