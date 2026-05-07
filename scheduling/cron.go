package scheduling

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CronExpr is a parsed 5-field cron expression
// (minute hour day-of-month month day-of-week).
type CronExpr struct {
	Minute     []int
	Hour       []int
	DayOfMonth []int
	Month      []int
	DayOfWeek  []int
}

// ParseCron returns a CronExpr from the canonical 5-field syntax.
// Each field accepts: a comma-separated list of values, the wildcard `*`,
// a range like `9-17`, and a `*/N` step. No predefined macros yet.
func ParseCron(expr string) (*CronExpr, error) {
	fields := strings.Fields(strings.TrimSpace(expr))
	if len(fields) != 5 {
		return nil, fmt.Errorf("cron: want 5 fields, got %d (%q)", len(fields), expr)
	}
	c := &CronExpr{}
	var err error
	if c.Minute, err = parseField(fields[0], 0, 59); err != nil {
		return nil, fmt.Errorf("minute: %w", err)
	}
	if c.Hour, err = parseField(fields[1], 0, 23); err != nil {
		return nil, fmt.Errorf("hour: %w", err)
	}
	if c.DayOfMonth, err = parseField(fields[2], 1, 31); err != nil {
		return nil, fmt.Errorf("dom: %w", err)
	}
	if c.Month, err = parseField(fields[3], 1, 12); err != nil {
		return nil, fmt.Errorf("month: %w", err)
	}
	if c.DayOfWeek, err = parseField(fields[4], 0, 6); err != nil {
		return nil, fmt.Errorf("dow: %w", err)
	}
	return c, nil
}

func parseField(field string, lo, hi int) ([]int, error) {
	out := make(map[int]struct{})
	for _, part := range strings.Split(field, ",") {
		step := 1
		if i := strings.Index(part, "/"); i >= 0 {
			s, err := strconv.Atoi(part[i+1:])
			if err != nil || s <= 0 {
				return nil, fmt.Errorf("bad step %q", part)
			}
			step = s
			part = part[:i]
		}
		switch {
		case part == "*":
			for v := lo; v <= hi; v += step {
				out[v] = struct{}{}
			}
		case strings.Contains(part, "-"):
			ab := strings.SplitN(part, "-", 2)
			a, err1 := strconv.Atoi(ab[0])
			b, err2 := strconv.Atoi(ab[1])
			if err1 != nil || err2 != nil || a < lo || b > hi || a > b {
				return nil, fmt.Errorf("bad range %q", part)
			}
			for v := a; v <= b; v += step {
				out[v] = struct{}{}
			}
		default:
			v, err := strconv.Atoi(part)
			if err != nil || v < lo || v > hi {
				return nil, fmt.Errorf("bad value %q", part)
			}
			out[v] = struct{}{}
		}
	}
	res := make([]int, 0, len(out))
	for v := range out {
		res = append(res, v)
	}
	// Sorted ascending so Next finds the right value.
	for i := 1; i < len(res); i++ {
		for j := i; j > 0 && res[j-1] > res[j]; j-- {
			res[j-1], res[j] = res[j], res[j-1]
		}
	}
	return res, nil
}

// Next returns the next time at or after `from` that matches expr.
// Falls forward by one minute at a time — adequate for cron-resolution scheduling.
func (c *CronExpr) Next(from time.Time) time.Time {
	t := from.Add(time.Minute - time.Duration(from.Second())*time.Second).Truncate(time.Second)
	for i := 0; i < 366*24*60; i++ {
		if c.matches(t) {
			return t
		}
		t = t.Add(time.Minute)
	}
	return time.Time{}
}

func (c *CronExpr) matches(t time.Time) bool {
	if !contains(c.Minute, t.Minute()) {
		return false
	}
	if !contains(c.Hour, t.Hour()) {
		return false
	}
	if !contains(c.Month, int(t.Month())) {
		return false
	}
	dom := contains(c.DayOfMonth, t.Day())
	dow := contains(c.DayOfWeek, int(t.Weekday()))
	// Cron semantics: when both DayOfMonth and DayOfWeek are restricted
	// (neither is "*"-equivalent), match if EITHER fires.
	if isRestricted(c.DayOfMonth, 1, 31) && isRestricted(c.DayOfWeek, 0, 6) {
		return dom || dow
	}
	return dom && dow
}

func contains(xs []int, v int) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func isRestricted(xs []int, lo, hi int) bool {
	return len(xs) != hi-lo+1
}
