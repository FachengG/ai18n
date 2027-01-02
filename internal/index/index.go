// Package index holds the location-index data types, SQLite query helpers and
// watch-interval validation shared by the catalog and config. The SQLite driver
// is only linked in native builds (see query.go / query_stub.go).
package index

import (
	"fmt"
	"time"
)

const (
	// DefaultWatchInterval is the default polling interval for Watch.
	DefaultWatchInterval = 30 * time.Second
	// MinWatchInterval is the smallest allowed Watch polling interval.
	MinWatchInterval = 100 * time.Millisecond
	// MaxWatchInterval is the largest allowed Watch polling interval.
	MaxWatchInterval = 24 * time.Hour
)

// ValidateWatchInterval checks that interval is within
// [MinWatchInterval, MaxWatchInterval].
func ValidateWatchInterval(interval time.Duration) error {
	if interval < MinWatchInterval || interval > MaxWatchInterval {
		return fmt.Errorf("watch interval %s out of range (allowed %s..%s)", interval, MinWatchInterval, MaxWatchInterval)
	}
	return nil
}

// ParseWatchInterval parses a Go duration string and validates Watch bounds.
func ParseWatchInterval(value string) (time.Duration, error) {
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q: %w", value, err)
	}
	if err := ValidateWatchInterval(d); err != nil {
		return 0, err
	}
	return d, nil
}

// LocationRow is one row of the SQLite variable-location index: a generated
// message variable or recognized semantic-key string literal.
type LocationRow struct {
	Tag       string `json:"tag"`
	Variable  string `json:"variable"`
	Source    string `json:"source"`
	File      string `json:"file"`
	Line      int    `json:"line"`
	StartByte int    `json:"start_byte"`
	EndByte   int    `json:"end_byte"`
}

// LocationFilter narrows a Locations query. Empty fields match everything;
// Tag and Variable match exactly, Source and File match substrings.
type LocationFilter struct {
	Tag      string
	Variable string
	Source   string
	File     string
}

// Schema is the SQLite schema for the incremental location index.
const Schema = `
CREATE TABLE IF NOT EXISTS indexed_files (
	file TEXT PRIMARY KEY,
	sha256 TEXT NOT NULL,
	size INTEGER NOT NULL,
	mtime_ns INTEGER NOT NULL,
	scanned_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS message_locations (
	tag TEXT NOT NULL,
	variable TEXT NOT NULL,
	source TEXT NOT NULL,
	file TEXT NOT NULL,
	line INTEGER NOT NULL,
	start_byte INTEGER NOT NULL,
	end_byte INTEGER NOT NULL,
	PRIMARY KEY (tag, file, start_byte)
);
CREATE INDEX IF NOT EXISTS idx_message_locations_file ON message_locations(file, line, start_byte);
CREATE INDEX IF NOT EXISTS idx_message_locations_variable ON message_locations(variable);
CREATE TABLE IF NOT EXISTS index_meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`
