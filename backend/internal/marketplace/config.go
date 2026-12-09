package marketplace

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // zone names must resolve on every platform, including hosts without a zoneinfo database
)

// ConfigError says which setting of an install is wrong and why. Reason is a short stable code the admin UI
// translates.
type ConfigError struct {
	Key    string
	Reason string
}

func (e *ConfigError) Error() string { return "marketplace: setting " + e.Key + ": " + e.Reason }

// Reasons of a ConfigError.
const (
	ReasonUnknown  = "unknown"
	ReasonRequired = "required"
	ReasonType     = "type"
	ReasonRange    = "range"
	ReasonLength   = "length"
	ReasonPattern  = "pattern"
	ReasonOption   = "option"
	ReasonChannel  = "channel"
	ReasonFormat   = "format"
)

var timeRe = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)

// ChannelChecker tells whether a channel id may be used by a bot (a group channel that exists).
type ChannelChecker func(channelID string) bool

func (f *Field) fail(reason string) error { return &ConfigError{Key: f.Key, Reason: reason} }

// coerce validates one value against the field and returns it in its canonical type (string, float64 or bool).
func (f *Field) coerce(v any, chk ChannelChecker) (any, error) {
	switch f.Type {
	case FieldBool:
		switch t := v.(type) {
		case bool:
			return t, nil
		case string:
			if b, err := strconv.ParseBool(t); err == nil {
				return b, nil
			}
		}
		return nil, f.fail(ReasonType)
	case FieldNumber:
		var n float64
		switch t := v.(type) {
		case float64:
			n = t
		case int:
			n = float64(t)
		case string:
			p, err := strconv.ParseFloat(strings.TrimSpace(t), 64)
			if err != nil {
				return nil, f.fail(ReasonType)
			}
			n = p
		default:
			return nil, f.fail(ReasonType)
		}
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, f.fail(ReasonType)
		}
		if (f.Min != nil && n < *f.Min) || (f.Max != nil && n > *f.Max) {
			return nil, f.fail(ReasonRange)
		}
		return n, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, f.fail(ReasonType)
	}
	s = strings.TrimSpace(s)
	max := f.MaxLength
	if max == 0 {
		max = 200
		if f.Type == FieldText {
			max = 2000
		}
	}
	if runes(s) > max {
		return nil, f.fail(ReasonLength)
	}
	if s == "" {
		return s, nil
	}
	switch f.Type {
	case FieldString:
		if strings.ContainsAny(s, "\r\n") {
			return nil, f.fail(ReasonFormat)
		}
		if f.Pattern != "" && !regexp.MustCompile("^(?:"+f.Pattern+")$").MatchString(s) {
			return nil, f.fail(ReasonPattern)
		}
	case FieldSelect:
		for _, o := range f.Options {
			if o.Value == s {
				return s, nil
			}
		}
		return nil, f.fail(ReasonOption)
	case FieldChannel:
		if chk != nil && !chk(s) {
			return nil, f.fail(ReasonChannel)
		}
	}
	return s, nil
}

// ValidateConfig checks an admin's settings against the definition's schema and returns them normalised, with the
// defaults filled in. Settings the schema does not know are refused. chk may be nil to skip the channel check.
func (d *Definition) ValidateConfig(in map[string]any, chk ChannelChecker) (map[string]any, error) {
	for k := range in {
		if d.field(k) == nil {
			return nil, &ConfigError{Key: k, Reason: ReasonUnknown}
		}
	}
	out := map[string]any{}
	for i := range d.Config {
		f := &d.Config[i]
		v, given := in[f.Key]
		if !given || v == nil {
			v = f.Default
		}
		if s, isStr := v.(string); v == nil || (isStr && strings.TrimSpace(s) == "") {
			if f.Required {
				return nil, f.fail(ReasonRequired)
			}
			if f.Type == FieldString || f.Type == FieldText || f.Type == FieldChannel {
				out[f.Key] = ""
			} else if v != nil {
				out[f.Key] = v
			}
			continue
		}
		c, err := f.coerce(v, chk)
		if err != nil {
			return nil, err
		}
		out[f.Key] = c
	}
	for _, k := range []string{"time", "timezone", "feed_url", "dates"} {
		s, _ := out[k].(string)
		if s == "" {
			continue
		}
		if err := checkKnownSetting(k, s); err != nil {
			return nil, &ConfigError{Key: k, Reason: ReasonFormat}
		}
	}
	return out, nil
}

// checkKnownSetting validates the settings the engine gives a meaning to.
func checkKnownSetting(key, s string) error {
	switch key {
	case "time":
		if !timeRe.MatchString(s) {
			return fmt.Errorf("time must be HH:MM")
		}
	case "timezone":
		if _, err := time.LoadLocation(s); err != nil {
			return err
		}
	case "feed_url":
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
			return fmt.Errorf("feed_url must be an http or https address")
		}
	case "dates":
		for _, line := range strings.Split(s, "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			if _, ok := parseDateLine(line); !ok {
				return fmt.Errorf("bad date line")
			}
		}
	}
	return nil
}

// dateLine is one line of a `dates` setting: "MM-DD | Name | note".
type dateLine struct {
	Month time.Month
	Day   int
	Name  string
	Note  string
}

func parseDateLine(line string) (dateLine, bool) {
	parts := strings.SplitN(line, "|", 3)
	if len(parts) < 2 {
		return dateLine{}, false
	}
	md := strings.Split(strings.TrimSpace(parts[0]), "-")
	if len(md) != 2 {
		return dateLine{}, false
	}
	m, err1 := strconv.Atoi(md[0])
	d, err2 := strconv.Atoi(md[1])
	if err1 != nil || err2 != nil || m < 1 || m > 12 || d < 1 || d > 31 {
		return dateLine{}, false
	}
	// Feb 30 and friends never happen, so refuse them; Feb 29 is allowed (a leap day).
	if d > time.Date(2024, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day() {
		return dateLine{}, false
	}
	dl := dateLine{Month: time.Month(m), Day: d, Name: strings.TrimSpace(parts[1])}
	if dl.Name == "" {
		return dateLine{}, false
	}
	if len(parts) == 3 {
		dl.Note = strings.TrimSpace(parts[2])
	}
	return dl, true
}
