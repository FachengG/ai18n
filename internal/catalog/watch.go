package catalog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/FachengG/ai18n/internal/index"
)

const (
	// DefaultWatchInterval is the default polling interval for Watch.
	DefaultWatchInterval = index.DefaultWatchInterval
	// MinWatchInterval is the smallest allowed Watch polling interval.
	MinWatchInterval = index.MinWatchInterval
	// MaxWatchInterval is the largest allowed Watch polling interval.
	MaxWatchInterval = index.MaxWatchInterval
)

// ValidateWatchInterval checks that interval is within
// [MinWatchInterval, MaxWatchInterval].
func ValidateWatchInterval(interval time.Duration) error {
	return index.ValidateWatchInterval(interval)
}

// Watch polls Go source files for changes at interval (default
// m.WatchInterval or DefaultWatchInterval, bounded by MinWatchInterval and
// MaxWatchInterval). It runs one Update immediately, then on each metadata
// change runs Update again — Update incrementally refreshes the SQLite
// variable-location index for changed files only — and calls onChange with the
// resulting report. It blocks until ctx is canceled and returns nil on clean
// cancellation, or the Update/signature error.
//
// Watch intentionally uses portable metadata polling instead of fsnotify or
// inotify events. Like air's `poll = true` mode, this trades a small periodic
// stat cost for deterministic change detection across Windows, Docker Desktop,
// and WSL2 /mnt/c (9P) boundaries where native event propagation can be lost.
// Linux and macOS are verified; Windows binaries are built and published, but
// Windows watch behavior is not yet runtime-tested.
func (m *Manager) Watch(ctx context.Context, interval time.Duration, onChange func(UpdateReport)) error {
	if interval == 0 {
		interval = m.WatchInterval
	}
	if interval == 0 {
		interval = DefaultWatchInterval
	}
	if err := ValidateWatchInterval(interval); err != nil {
		return err
	}
	run := func() (UpdateReport, error) {
		report, err := m.Update()
		if err != nil {
			return UpdateReport{}, err
		}
		if onChange != nil {
			onChange(report)
		}
		return report, nil
	}
	last, err := m.sourceMetadataSignature()
	if err != nil {
		return err
	}
	if _, err := run(); err != nil {
		return err
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			sig, err := m.sourceMetadataSignature()
			if err != nil {
				return err
			}
			if sig == last {
				continue
			}
			if _, err := run(); err != nil {
				return err
			}
			last = sig
		}
	}
}

// sourceMetadataSignature fingerprints scanned Go source files using only
// path, size and nanosecond mtime metadata (no file content is read), so the
// watch poll is cheap, works without OS file-event APIs (fsnotify/inotify) on
// Windows/Docker Desktop/WSL2, and respects ignore rules. Content is
// read/hashed only when this signature changes and Update refreshes the
// incremental index.
func (m *Manager) sourceMetadataSignature() (string, error) {
	h := sha256.New()
	for _, path := range m.sourceFiles() {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(m.Root, path)
		if err != nil {
			rel = path
		}
		_, _ = fmt.Fprintf(h, "%s\x00%d\x00%d\x00", filepath.ToSlash(rel), info.Size(), info.ModTime().UnixNano())
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// parseWatchInterval parses a Go duration string and validates Watch bounds.
func parseWatchInterval(value string) (time.Duration, error) {
	return index.ParseWatchInterval(value)
}
