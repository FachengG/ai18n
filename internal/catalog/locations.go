package catalog

import (
	"path/filepath"
	"strings"

	"github.com/FachengG/ai18n/internal/index"
)

// LocationRow and LocationFilter are re-exported from internal/index.
type LocationRow = index.LocationRow

// LocationFilter narrows a Locations query.
type LocationFilter = index.LocationFilter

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
