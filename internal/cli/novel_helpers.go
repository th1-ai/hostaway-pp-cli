// Copyright 2026 piersthackray. Licensed under Apache-2.0. See LICENSE.
// Hand-written helpers for novel (transcendence) commands.

package cli

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"hostaway-pp-cli/internal/store"
)

// parseSortKey parses "field:dir" sort flags. Falls back to defaults when the
// input is empty or malformed.
func parseSortKey(s, defaultField, defaultDir string) (field, dir string) {
	field, dir = defaultField, defaultDir
	if s == "" {
		return
	}
	parts := strings.SplitN(s, ":", 2)
	if parts[0] != "" {
		field = parts[0]
	}
	if len(parts) == 2 && (parts[1] == "asc" || parts[1] == "desc") {
		dir = parts[1]
	}
	return
}

// parseWindow accepts "30d", "60d", "90d", "12h", "7d" or any time.ParseDuration string.
func parseWindow(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	re := regexp.MustCompile(`^(\d+)d$`)
	if m := re.FindStringSubmatch(s); m != nil {
		n, _ := strconv.Atoi(m[1])
		return time.Duration(n) * 24 * time.Hour, nil
	}
	return time.ParseDuration(s)
}

// parsePercent accepts "5%" or "5" and returns 0.05.
func parsePercent(s string) (float64, error) {
	if s == "" {
		return 0, nil
	}
	if s[len(s)-1] == '%' {
		s = s[:len(s)-1]
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return v / 100.0, nil
}

// openLocalStore opens the local SQLite store using the default db path.
func openLocalStore(ctx interface{ Done() <-chan struct{} }) (*store.Store, error) {
	_ = ctx
	dbPath := defaultDBPath("hostaway-pp-cli")
	return store.Open(dbPath)
}

// listAsMaps fetches every row of a resource type as []map[string]any.
// Returns nil, nil when the store is empty (caller should print empty-store hint).
func listAsMaps(s *store.Store, resourceType string) ([]map[string]any, error) {
	raw, err := s.List(resourceType, 100000)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	out := make([]map[string]any, 0, len(raw))
	for _, r := range raw {
		var m map[string]any
		if json.Unmarshal(r, &m) != nil {
			continue
		}
		out = append(out, m)
	}
	return out, nil
}

// strField returns obj[key] as string, trying snake_case and camelCase.
func strField(obj map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := obj[k]; ok && v != nil {
			switch t := v.(type) {
			case string:
				return t
			case float64:
				if t == float64(int64(t)) {
					return fmt.Sprintf("%d", int64(t))
				}
				return fmt.Sprintf("%g", t)
			default:
				return fmt.Sprintf("%v", t)
			}
		}
	}
	return ""
}

// numField returns obj[key] as float64.
func numField(obj map[string]any, keys ...string) float64 {
	for _, k := range keys {
		if v, ok := obj[k]; ok && v != nil {
			switch t := v.(type) {
			case float64:
				return t
			case int:
				return float64(t)
			case int64:
				return float64(t)
			case string:
				if f, err := strconv.ParseFloat(t, 64); err == nil {
					return f
				}
			}
		}
	}
	return 0
}

// parseDate parses YYYY-MM-DD into a time.Time at UTC midnight.
func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}
	if len(s) >= 10 {
		s = s[:10]
	}
	return time.Parse("2006-01-02", s)
}

// emptyStoreHint writes a one-line "run sync first" stderr message and returns nil.
func emptyStoreHint(errStream interface{ Write(p []byte) (int, error) }, resource string) {
	msg := fmt.Sprintf("no %s in local store — run 'hostaway-pp-cli sync' first\n", resource)
	_, _ = errStream.Write([]byte(msg))
}
