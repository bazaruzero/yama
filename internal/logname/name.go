// Package logname validates log filenames and selects numbered logs.
package logname

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultMask names files by agent, UTC day and daily sequence.
const DefaultMask = "yama-{agent.name}-{date}-{seq}.log"

// DashboardMask names files by dashboard, UTC day and daily sequence.
const DashboardMask = "yama-web-{ui.name}-{date}-{seq}.log"

var (
	portable  = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	device    = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\.|$)`)
	ambiguous = regexp.MustCompile(`\{(agent|ui)\.name\}[0-9]*\{seq\}|\{seq\}[0-9]*\{(agent|ui)\.name\}`)
)

// ValidComponent reports whether a name is portable as a single filename.
func ValidComponent(name string) bool {
	return portable.MatchString(name) && !strings.HasPrefix(name, ".") &&
		!strings.HasSuffix(name, ".") && !device.MatchString(name)
}

// ValidBasename checks a plain log name independently of the current
// template. A marker may still refer to a previously configured mask.
func ValidBasename(name string) bool {
	return len(name)+len(".gz") <= 255 && ValidComponent(name) && !strings.HasSuffix(strings.ToLower(name), ".gz")
}

// Key identifies a log by UTC day (YYYY-MM-DD) and positive sequence.
type Key struct {
	Date string
	Seq  uint64
}

// Compare orders keys by date and then numeric sequence.
func (k Key) Compare(other Key) int {
	if k.Date != other.Date {
		return strings.Compare(k.Date, other.Date)
	}
	return cmp.Compare(k.Seq, other.Seq)
}

// Pattern describes one instance's log filenames.
type Pattern struct {
	mask    string
	matcher *regexp.Regexp
}

// Compile validates the mask and filename-safe agent identity.
func Compile(mask, agent string) (*Pattern, error) {
	return compile(mask, agent, "agent.name")
}

// CompileDashboard validates the dashboard mask and filename-safe UI identity.
func CompileDashboard(mask, name string) (*Pattern, error) {
	return compile(mask, name, "ui.name")
}

func compile(mask, name, field string) (*Pattern, error) {
	if len(name) > 255 || !ValidComponent(name) {
		return nil, fmt.Errorf("%s must be a portable filename using letters, digits, dots, hyphens or underscores", field)
	}
	placeholder := "{" + field + "}"
	tokens := []string{placeholder, "{date}", "{seq}"}
	for _, token := range tokens {
		if strings.Count(mask, token) != 1 {
			return nil, fmt.Errorf("log.file_mask requires %s, {date} and {seq} exactly once each", placeholder)
		}
	}
	// Extra braces could turn the substituted name into another placeholder.
	if strings.Count(mask, "{") != len(tokens) || strings.Count(mask, "}") != len(tokens) {
		return nil, errors.New("log.file_mask contains unexpected braces")
	}
	// Otherwise a longer name could absorb digits from the sequence.
	if ambiguous.MatchString(mask) {
		return nil, fmt.Errorf("log.file_mask requires a non-digit separator between %s and {seq}", placeholder)
	}
	mask = strings.Replace(mask, placeholder, name, 1)
	// Sequence 1 catches device names such as COM1. Reserve space for
	// all 20 digits of a uint64 and the optional gzip suffix.
	sample := strings.NewReplacer("{date}", "2006-01-02", "{seq}", "1").Replace(mask)
	if len(sample)+19+len(".gz") > 255 {
		return nil, fmt.Errorf("log.file_mask and %s produce a filename longer than 255 bytes", field)
	}
	if !ValidBasename(sample) {
		return nil, errors.New("log.file_mask must produce a visible portable filename without a .gz suffix")
	}
	expr := strings.NewReplacer(
		regexp.QuoteMeta("{date}"), `(?P<date>[0-9]{4}-[0-9]{2}-[0-9]{2})`,
		regexp.QuoteMeta("{seq}"), `(?P<seq>[1-9][0-9]*)`,
	).Replace(regexp.QuoteMeta(mask))
	return &Pattern{mask, regexp.MustCompile("^" + expr + "$")}, nil
}

// Render returns the uncompressed basename, or "" for an invalid key.
func (p *Pattern) Render(k Key) string {
	if _, err := time.Parse(time.DateOnly, k.Date); err != nil || k.Seq == 0 {
		return ""
	}
	name := strings.Replace(p.mask, "{date}", k.Date, 1)
	return strings.Replace(name, "{seq}", strconv.FormatUint(k.Seq, 10), 1)
}

// Parse recognizes only canonical basenames for this instance and mask.
func (p *Pattern) Parse(name string) (key Key, compressed, ok bool) {
	k, gz, err := p.parse(name)
	if err != nil {
		return Key{}, false, false
	}
	return k, gz, k.Date != ""
}

// An empty date means an unrelated file. Preserve the date on overflow
// so discovery can fail safely for the affected series.
func (p *Pattern) parse(name string) (Key, bool, error) {
	base, compressed := strings.CutSuffix(name, ".gz")
	m := p.matcher.FindStringSubmatch(base)
	if m == nil {
		return Key{}, false, nil
	}
	date := m[p.matcher.SubexpIndex("date")]
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return Key{}, false, nil
	}
	seq, err := strconv.ParseUint(m[p.matcher.SubexpIndex("seq")], 10, 64)
	return Key{date, seq}, compressed, err
}

var errOverflow = errors.New("log sequence exceeds uint64 range")

// Next advances the sequence within the same day.
func (k Key) Next() (Key, error) {
	if k.Seq == math.MaxUint64 {
		return Key{}, errOverflow
	}
	k.Seq++
	return k, nil
}

// Select chooses the log to append to or create on startup.
// Only append-only logs can resume a previous day's file. A gzip at
// the latest sequence rules out reopening any existing plain file.
func (p *Pattern) Select(names []string, now time.Time, rotation bool) (key Key, resume bool, err error) {
	today := Key{Date: now.UTC().Format(time.DateOnly)}
	var latest Key
	var compressed bool
	var overflowDate string
	for _, name := range names {
		k, gz, err := p.parse(name)
		if k.Date == "" || rotation && k.Date != today.Date {
			continue
		}
		if err != nil {
			overflowDate = max(overflowDate, k.Date)
		}
		if k.Date == today.Date {
			today.Seq = max(today.Seq, k.Seq)
		}
		if k.Compare(latest) > 0 || k == latest && gz {
			latest, compressed = k, gz
		}
	}
	if overflowDate != "" && overflowDate == latest.Date {
		return Key{}, false, errOverflow
	}
	if latest.Seq > 0 && !compressed {
		return latest, true, nil
	}
	next, err := today.Next()
	return next, false, err
}
