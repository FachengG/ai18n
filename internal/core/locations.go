package core

import (
	"path/filepath"
	"strings"
)

// LocationRow is one row of the SQLite variable-location index: a generated
// message variable or recognized semantic-key string literal (message tag,
// variable name or key:<key>, source text) used at a concrete file and
// 1-based line number. StartByte and EndByte are 0-based byte offsets in the
// UTF-8 file ([StartByte, EndByte)) covering the full `i18n.VarName` selector
// expression or key string literal, so agents can edit the exact reference
// without searching.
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

// locationsDBDisabled reports whether the SQLite location index is disabled
// via LocationsDB "none" or "-".
func (m *Manager) locationsDBDisabled() bool {
	value := strings.ToLower(strings.TrimSpace(m.LocationsDB))
	return value == "none" || value == "-"
}

// locationsDBPath resolves the SQLite index path: configured LocationsDB
// (relative paths resolve against Root) or locations.sqlite next to the
// manifest (default backend/i18n/locations.sqlite, or the manifest's own
// directory when the manifest is elsewhere such as i18n/manifest.json).
// Disabled indexes return "".
func (m *Manager) locationsDBPath() string {
	if m.locationsDBDisabled() {
		return ""
	}
	if strings.TrimSpace(m.LocationsDB) != "" {
		return m.resolve(m.LocationsDB)
	}
	return filepath.Join(filepath.Dir(m.manifestPath()), "locations.sqlite")
}
