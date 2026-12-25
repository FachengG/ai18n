//go:build js || wasm

package ai18n

import "fmt"

// refreshLocationsIndex is unavailable in WebAssembly builds (there is no
// filesystem SQLite driver there); the CLI binary and native library maintain
// the incremental index.
func (m *Manager) refreshLocationsIndex(doc Manifest) ([]varUsage, error) {
	return nil, fmt.Errorf("locations database is not available in WebAssembly builds")
}

// Locations reports that the SQLite index is unavailable in WebAssembly builds.
func (m *Manager) Locations(filter LocationFilter) ([]LocationRow, error) {
	return nil, fmt.Errorf("locations database is not available in WebAssembly builds")
}
