package frames

import (
	"fmt"
	"strings"
	"time"
)

// Date is an EPP xs:date value (YYYY-MM-DD), as opposed to the xs:dateTime
// values most EPP elements use. It marshals as "2006-01-02".
// RFC 5731 Section 3.2.3: https://www.rfc-editor.org/rfc/rfc5731.html#section-3.2.3
//
// On input it also accepts a full RFC 3339 timestamp, from which only the
// calendar date (in UTC) is kept, so values copied from an <info> response's
// <exDate> can be passed straight through.
type Date struct {
	time.Time
}

// NewDate builds a Date from year, month and day.
func NewDate(year int, month time.Month, day int) Date {
	return Date{time.Date(year, month, day, 0, 0, 0, 0, time.UTC)}
}

// DateOf truncates t to its calendar date in UTC.
func DateOf(t time.Time) Date {
	u := t.UTC()
	return NewDate(u.Year(), u.Month(), u.Day())
}

// ParseDate accepts "YYYY-MM-DD" or an RFC 3339 timestamp.
func ParseDate(s string) (Date, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return Date{t}, nil
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return DateOf(t), nil
	}
	return Date{}, fmt.Errorf("frames: invalid date %q (want YYYY-MM-DD)", s)
}

// String returns the xs:date form.
func (d Date) String() string { return d.Time.Format("2006-01-02") }

// MarshalText implements encoding.TextMarshaler (used by encoding/xml).
func (d Date) MarshalText() ([]byte, error) { return []byte(d.String()), nil }

// UnmarshalText implements encoding.TextUnmarshaler.
func (d *Date) UnmarshalText(b []byte) error {
	p, err := ParseDate(string(b))
	if err != nil {
		return err
	}
	*d = p
	return nil
}
