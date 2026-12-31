package tools

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/common/model"
)

// defaultWindow is how far back a range starts when the caller names no start.
const defaultWindow = time.Hour

// ArgumentError is an argument the tool can't use.
type ArgumentError struct{ Message string }

func (e *ArgumentError) Error() string { return e.Message }

// InvalidArgument returns an ArgumentError.
func InvalidArgument(format string, args ...any) error {
	return &ArgumentError{Message: fmt.Sprintf(format, args...)}
}

// LimitArgs caps how many items a tool returns.
type LimitArgs struct {
	Limit int `json:"limit,omitempty" jsonschema:"Most items to return. The server's configured maximum caps it."`
}

// MatchArgs narrow a metadata lookup to some series and a time range.
type MatchArgs struct {
	RangeArgs
	Match string `json:"match,omitempty" jsonschema:"Series selector to look in, such as up or {job=\"api\"}. Defaults to every series."`
}

// Matches returns the selector as the API's match[] values.
func (a MatchArgs) Matches() []string {
	if a.Match == "" {
		return nil
	}
	return []string{a.Match}
}

// RangeArgs are the ends of a time range.
type RangeArgs struct {
	Start string `json:"start,omitempty" jsonschema:"Start of the range: RFC 3339, Unix seconds, now, or now-<duration> such as now-6h. Defaults to one hour before the end."`
	End   string `json:"end,omitempty" jsonschema:"End of the range, in the same formats. Defaults to now."`
}

// Range parses the ends and applies their defaults.
func (a RangeArgs) Range() (start, end time.Time, err error) {
	now := time.Now()
	if end, err = parseTime("end", a.End, now, now); err != nil {
		return start, end, err
	}
	if start, err = parseTime("start", a.Start, now, end.Add(-defaultWindow)); err != nil {
		return start, end, err
	}
	if !start.Before(end) {
		return start, end, InvalidArgument("start must be before end")
	}
	return start, end, nil
}

// ParseTime parses an instant, where empty means now.
func ParseTime(name, value string) (time.Time, error) {
	now := time.Now()
	return parseTime(name, value, now, now)
}

func parseTime(name, value string, now, fallback time.Time) (time.Time, error) {
	if value == "" {
		return fallback, nil
	}
	if value == "now" {
		return now, nil
	}
	if ago, ok := strings.CutPrefix(value, "now-"); ok {
		if d, err := model.ParseDuration(ago); err == nil {
			return now.Add(-time.Duration(d)), nil
		}
	} else if sec, err := strconv.ParseInt(value, 10, 64); err == nil {
		return time.Unix(sec, 0), nil
	} else if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, nil
	}
	return time.Time{}, InvalidArgument("%s must be RFC 3339, Unix seconds, now or now-<duration>", name)
}
