package api

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"time"
	"unicode/utf8"

	"github.com/bazaruzero/yama/internal/dynamic"
	"github.com/bazaruzero/yama/internal/source"
	"github.com/bazaruzero/yama/internal/store"
)

func (s *Server) handleMetricHistory(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || !utf8.ValidString(name) || !validHistoryQuery(query) {
		writeError(w, http.StatusBadRequest, "invalid metric history parameters")
		return
	}
	from, fromErr := parseTimeParam(query, "from", time.Time{}, true)
	to, toErr := parseTimeParam(query, "to", time.Time{}, true)
	if fromErr != nil || toErr != nil || !to.After(from) {
		writeError(w, http.StatusBadRequest, "expected RFC3339 from and to with from before to")
		return
	}
	cursor, err := decodeHistoryCursor(query.Get("cursor"))
	if err != nil || (cursor != nil && (!cursor.Timestamp.After(from) || cursor.Timestamp.After(to))) {
		writeError(w, http.StatusBadRequest, "invalid history cursor")
		return
	}
	id, ok := s.selectSource(w, r)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), historyTimeout)
	defer cancel()
	page, err := s.store.ScalarHistory(ctx, name, from, to, cursor)
	var body []byte
	if err == nil {
		body, err = encodeScalarHistory(ctx, page)
	}
	switch {
	case ctx.Err() != nil:
		writeError(w, http.StatusRequestTimeout, "metric history request was canceled or timed out")
	case errors.Is(err, store.ErrHistoryCursor):
		writeError(w, http.StatusBadRequest, "invalid history cursor")
	case errors.Is(err, dynamic.ErrRangeLimit):
		w.Header().Set(source.IDHeader, id)
		writeError(w, http.StatusUnprocessableEntity, "metric history exceeds the response limit")
	case errors.Is(err, errNonFinite):
		s.metricReadFailed(w, "non-finite numeric value")
	case err != nil:
		s.metricReadFailed(w, "storage query failed")
	default:
		w.Header().Set(source.IDHeader, id)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(body)
	}
}

func validHistoryQuery(q url.Values) bool {
	for key, values := range q {
		if len(values) != 1 || values[0] == "" {
			return false
		}
		switch key {
		case "from", "to", "source", "cursor":
		default:
			return false
		}
	}
	return q.Has("from") && q.Has("to")
}

// Encode the key space and the exact signed Unix nanoseconds. Numeric types
// share a key space, and only text can coexist with them at the same instant.
func encodeHistoryCursor(cursor *store.HistoryCursor) string {
	if cursor == nil {
		return ""
	}
	raw := [9]byte{'n'}
	if cursor.Text {
		raw[0] = 't'
	}
	binary.BigEndian.PutUint64(raw[1:], uint64(cursor.Timestamp.UnixNano()))
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func decodeHistoryCursor(value string) (*store.HistoryCursor, error) {
	if value == "" {
		return nil, nil
	}
	if len(value) != base64.RawURLEncoding.EncodedLen(9) {
		return nil, store.ErrHistoryCursor
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(raw) != 9 || (raw[0] != 'n' && raw[0] != 't') {
		return nil, store.ErrHistoryCursor
	}
	ts := time.Unix(0, int64(binary.BigEndian.Uint64(raw[1:]))).UTC()
	return &store.HistoryCursor{Timestamp: ts, Text: raw[0] == 't'}, nil
}

func encodeScalarHistory(ctx context.Context, page store.HistoryPage) ([]byte, error) {
	return encodeScalarPage(ctx, page, encodeHistoryCursor(page.Next))
}

func encodeScalarPage(ctx context.Context, page store.HistoryPage, next string) ([]byte, error) {
	b := historyBuffer{limit: dynamic.MaxHistoryBytes}
	if err := b.appendScalar(ctx, `{"at_start":`, page.AtStart); err != nil {
		return nil, err
	}
	if err := b.appendScalar(ctx, `,"at_end":`, page.AtEnd); err != nil {
		return nil, err
	}
	if err := b.append([]byte(`,"records":[`)); err != nil {
		return nil, err
	}
	separator := ""
	for i := range page.Records {
		if err := b.appendScalar(ctx, separator, &page.Records[i]); err != nil {
			return nil, err
		}
		separator = ","
	}
	if err := b.append([]byte(`],"next":"` + next + `"}`)); err != nil {
		return nil, err
	}
	return b.body, ctx.Err()
}

var errNonFinite = errors.New("non-finite numeric value")

func (b *historyBuffer) appendScalar(ctx context.Context, prefix string, p *store.Point) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if p == nil {
		return b.append([]byte(prefix + "null"))
	}
	prefix += `{"timestamp":"` + p.Timestamp.UTC().Format(time.RFC3339Nano) + `","type":"`
	switch p.Type {
	case "text":
		if err := b.append([]byte(prefix + `text","value":"`)); err != nil {
			return err
		}
		if err := appendTextValue(ctx, b, p.Text); err != nil {
			return err
		}
		return b.append([]byte(`"}`))
	case "counter", "gauge":
		value, err := json.Marshal(p.Value)
		if err != nil {
			return errNonFinite
		}
		return b.append([]byte(prefix + p.Type + `","value":` + string(value) + "}"))
	default:
		return errors.New("invalid scalar type")
	}
}
