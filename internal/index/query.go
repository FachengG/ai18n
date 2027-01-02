//go:build !js || !wasm

package index

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "modernc.org/sqlite"
)

// QueryLocations queries the SQLite variable-location index at path. It
// returns rows ordered by file, line, byte offset and tag.
func QueryLocations(path string, filter LocationFilter) ([]LocationRow, error) {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("locations database not found: %s (run \"ain update\" first)", path)
		}
		return nil, fmt.Errorf("locations database: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open locations database %s: %w", path, err)
	}
	defer func() { _ = db.Close() }()
	var where []string
	var args []any
	if v := strings.TrimSpace(filter.Tag); v != "" {
		where = append(where, "tag = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filter.Variable); v != "" {
		where = append(where, "variable = ?")
		args = append(args, v)
	}
	if v := strings.TrimSpace(filter.Source); v != "" {
		where = append(where, "source LIKE ?")
		args = append(args, "%"+v+"%")
	}
	if v := strings.TrimSpace(filter.File); v != "" {
		where = append(where, "file LIKE ?")
		args = append(args, "%"+v+"%")
	}
	query := `SELECT tag, variable, source, file, line, start_byte, end_byte FROM message_locations`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY file, line, start_byte, tag"
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query locations database: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []LocationRow{}
	for rows.Next() {
		var row LocationRow
		if err := rows.Scan(&row.Tag, &row.Variable, &row.Source, &row.File, &row.Line, &row.StartByte, &row.EndByte); err != nil {
			return nil, fmt.Errorf("scan location row: %w", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate locations: %w", err)
	}
	return out, nil
}
