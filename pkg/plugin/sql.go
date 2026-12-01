package plugin

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var leadingRead = regexp.MustCompile(`(?i)^(SELECT|WITH)\b`)
var timeFilter = regexp.MustCompile(`\$__timeFilter\(([A-Za-z][A-Za-z0-9_$#]*(?:\.[A-Za-z][A-Za-z0-9_$#]*)*)\)`)
var oracleCode = regexp.MustCompile(`ORA-[0-9]{5}`)

// Convenience filter only. Oracle privileges, not this filter, enforce read-only access.
func prepareSQL(raw string, from, to time.Time) (string, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
	if !leadingRead.MatchString(s) {
		return "", fmt.Errorf("only SELECT and WITH queries are accepted")
	}
	// Deliberately disallow semicolons even in literals in this MVP.
	if strings.Contains(s, ";") {
		return "", fmt.Errorf("multiple statements and internal semicolons are not supported")
	}
	// Time macros expand to UTC Oracle TIMESTAMP literals, intended for UTC columns.
	stamp := func(t time.Time) string { return "TIMESTAMP '" + t.UTC().Format("2006-01-02 15:04:05.000000") + "'" }
	if strings.Contains(s, "$__time") && (from.IsZero() || to.IsZero() || !from.Before(to)) {
		return "", fmt.Errorf("a valid Grafana time range is required for time macros")
	}
	s = timeFilter.ReplaceAllStringFunc(s, func(token string) string {
		col := timeFilter.FindStringSubmatch(token)[1]
		return "(" + col + " >= " + stamp(from) + " AND " + col + " < " + stamp(to) + ")"
	})
	s = strings.ReplaceAll(s, "$__timeFrom()", stamp(from))
	s = strings.ReplaceAll(s, "$__timeTo()", stamp(to))
	if strings.Contains(s, "$__time") {
		return "", fmt.Errorf("unsupported time macro; use $__timeFrom(), $__timeTo() or $__timeFilter(column)")
	}
	return s, nil
}
func columnKind(t string) string {
	t = strings.ToUpper(t)
	if strings.Contains(t, "TIMESTAMP") || t == "DATE" {
		return "time"
	}
	switch t {
	case "NUMBER", "FLOAT", "BINARY_FLOAT", "BINARY_DOUBLE", "DECIMAL", "INTEGER", "INT", "SMALLINT", "DOUBLE", "REAL":
		return "number"
	}
	return "string"
}
func convertValue(kind string, v any) (any, error) {
	switch kind {
	case "number":
		if v == nil {
			return (*float64)(nil), nil
		}
		var s string
		if b, ok := v.([]byte); ok {
			s = string(b)
		} else {
			s = fmt.Sprint(v)
		}
		n, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("unsupported numeric value")
		}
		return &n, nil
	case "time":
		if v == nil {
			return (*time.Time)(nil), nil
		}
		t, ok := v.(time.Time)
		if !ok {
			return nil, fmt.Errorf("driver did not return a time.Time; cast or format the column in SQL")
		}
		t = t.UTC()
		return &t, nil
	default:
		if v == nil {
			return (*string)(nil), nil
		}
		var s string
		if b, ok := v.([]byte); ok {
			s = string(b)
		} else {
			s = fmt.Sprint(v)
		}
		return &s, nil
	}
}
func safeDBError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("Oracle query canceled or timed out: %w", ctx.Err())
	}
	if code := oracleCode.FindString(err.Error()); code != "" {
		return fmt.Errorf("Oracle operation failed (%s)", code)
	}
	return fmt.Errorf("Oracle operation failed; check SQL, connection and driver compatibility")
}
