//go:build js && wasm

package index

import "fmt"

// QueryLocations is unavailable in WebAssembly builds (no SQLite driver).
func QueryLocations(path string, filter LocationFilter) ([]LocationRow, error) {
	return nil, fmt.Errorf("locations database is not available in WebAssembly builds")
}
