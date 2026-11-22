package server

import (
	"fmt"
	"net/url"
	"regexp"
	"time"
)

var customRefresh = regexp.MustCompile(`^[1-9][0-9]*[mh]$`)

func refreshInterval(q url.Values, fallback time.Duration) time.Duration {
	values := q["refresh"]
	if len(values) != 1 {
		return fallback
	}
	value := values[0]
	if value == "off" {
		return 0
	}
	switch value {
	case "5s", "10s", "30s", "1m", "5m":
		duration, _ := time.ParseDuration(value)
		return duration
	}
	if customRefresh.MatchString(value) {
		duration, err := time.ParseDuration(value)
		if err == nil && duration >= time.Minute && duration <= 24*time.Hour {
			return duration
		}
	}
	return fallback
}

func refreshValue(interval time.Duration) string {
	if interval == 0 {
		return "off"
	}
	if interval%time.Hour == 0 {
		return fmt.Sprintf("%dh", interval/time.Hour)
	}
	if interval%time.Minute == 0 {
		return fmt.Sprintf("%dm", interval/time.Minute)
	}
	return interval.String()
}
