package index

import (
	"path/filepath"
	"testing"
	"time"
)

func TestWatchIntervalValidation(t *testing.T) {
	d, err := ParseWatchInterval("30s")
	if err != nil || d != 30*time.Second {
		t.Fatalf("ParseWatchInterval(30s) = %v, %v", d, err)
	}
	if _, err := ParseWatchInterval("10ms"); err == nil {
		t.Fatal("expected out-of-range interval error")
	}
	if ValidateWatchInterval(0) == nil {
		t.Fatal("zero interval must be rejected")
	}
}

func TestQueryMissingDatabase(t *testing.T) {
	_, err := QueryLocations(filepath.Join(t.TempDir(), "missing.sqlite"), LocationFilter{})
	if err == nil {
		t.Fatal("expected missing database error")
	}
}
