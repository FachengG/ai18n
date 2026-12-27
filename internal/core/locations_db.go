//go:build !js || !wasm

package core

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const locationsDBSchema = `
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

// refreshLocationsIndex incrementally maintains the SQLite variable-location
// index. For each scanned Go source file it first compares size and nanosecond
// mtime with indexed_files; matching metadata reuses stored rows without
// reading content. Otherwise it reads the file, compares its SHA-256 (metadata
// only changes keep rows and update metadata), re-parses content changes/new
// files replacing that file's rows, and removes deleted files. The returned
// usages contain every active file reference (including reused rows) so Update
// can refresh manifest locations in the same pass.
func (m *Manager) refreshLocationsIndex(doc Manifest) ([]varUsage, error) {
	path := m.locationsDBPath()
	if path == "" {
		return m.extractVarUsages(doc)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("locations database: %w", err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open locations database %s: %w", path, err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.Exec(locationsDBSchema); err != nil {
		return nil, fmt.Errorf("initialize locations database %s: %w", path, err)
	}
	wantKeyFingerprint := semanticKeySetFingerprint(doc)
	storedKeyFingerprint := ""
	_ = db.QueryRow(`SELECT value FROM index_meta WHERE key = ?`, "semantic_keys").Scan(&storedKeyFingerprint)
	// Cache rows for semantic-key literals depend on the manifest key set and
	// extraction version. A missing/changed fingerprint (including upgrading an
	// older database with no index_meta table) forces one full reparse so
	// unchanged files gain new key rows and stale removed-key rows disappear.
	forceReparse := storedKeyFingerprint != wantKeyFingerprint

	type storedFile struct {
		hash    string
		size    int64
		mtimeNs int64
		rows    []varUsage
	}
	stored := map[string]*storedFile{}
	fileRows, err := db.Query(`SELECT file, sha256, size, mtime_ns FROM indexed_files`)
	if err != nil {
		return nil, fmt.Errorf("read indexed files: %w", err)
	}
	for fileRows.Next() {
		var file, hash string
		var size, mtimeNs int64
		if err := fileRows.Scan(&file, &hash, &size, &mtimeNs); err != nil {
			_ = fileRows.Close()
			return nil, fmt.Errorf("scan indexed file: %w", err)
		}
		stored[file] = &storedFile{hash: hash, size: size, mtimeNs: mtimeNs}
	}
	if err := fileRows.Err(); err != nil {
		_ = fileRows.Close()
		return nil, fmt.Errorf("iterate indexed files: %w", err)
	}
	_ = fileRows.Close()

	locRows, err := db.Query(`SELECT file, line, start_byte, end_byte, variable FROM message_locations ORDER BY file, line, start_byte, variable`)
	if err != nil {
		return nil, fmt.Errorf("read location rows: %w", err)
	}
	for locRows.Next() {
		var u varUsage
		if err := locRows.Scan(&u.file, &u.line, &u.startByte, &u.endByte, &u.name); err != nil {
			_ = locRows.Close()
			return nil, fmt.Errorf("scan location row: %w", err)
		}
		if strings.HasPrefix(u.name, semanticKeyUsagePrefix) {
			u.key = strings.TrimPrefix(u.name, semanticKeyUsagePrefix)
			u.name = ""
		}
		entry := stored[u.file]
		if entry == nil {
			entry = &storedFile{}
			stored[u.file] = entry
		}
		entry.rows = append(entry.rows, u)
	}
	if err := locRows.Err(); err != nil {
		_ = locRows.Close()
		return nil, fmt.Errorf("iterate location rows: %w", err)
	}
	_ = locRows.Close()

	type changedFile struct {
		hash    string
		size    int64
		mtimeNs int64
		parse   bool // content changed/new: replace message_locations rows
		usages  []varUsage
	}
	changed := map[string]changedFile{}
	seen := map[string]bool{}
	var all []varUsage
	for _, abs := range m.sourceFiles() {
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(m.Root, abs)
		if err != nil {
			rel = abs
		}
		rel = filepath.ToSlash(rel)
		seen[rel] = true
		entry, known := stored[rel]
		// Fast path: unchanged size and nanosecond mtime -> reuse rows without
		// reading the file content at all (unless the semantic key fingerprint
		// changed and a full reparse is required).
		if !forceReparse && known && entry.size == info.Size() && entry.mtimeNs == info.ModTime().UnixNano() {
			all = append(all, entry.rows...)
			continue
		}
		raw, err := os.ReadFile(abs)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(raw)
		hash := hex.EncodeToString(sum[:])
		if !forceReparse && known && entry.hash == hash {
			// Metadata-only change (for example git touch): keep rows, update
			// indexed_files metadata.
			changed[rel] = changedFile{hash: hash, size: info.Size(), mtimeNs: info.ModTime().UnixNano(), parse: false}
			all = append(all, entry.rows...)
			continue
		}
		usages, err := extractUsagesFromSource(m.Root, abs, raw, manifestSemanticKeys(doc))
		if err != nil {
			return nil, err
		}
		changed[rel] = changedFile{hash: hash, size: info.Size(), mtimeNs: info.ModTime().UnixNano(), parse: true, usages: usages}
		all = append(all, usages...)
	}
	var removed []string
	for file := range stored {
		if !seen[file] {
			removed = append(removed, file)
		}
	}

	// Validate variable names before mutating the database so an unknown
	// reference never leaves a partially updated index.
	byName := map[string]ManifestMessage{}
	byKey := map[string]ManifestMessage{}
	for _, msg := range doc.Messages {
		byName[messageVarNameForMessage(doc, msg)] = msg
		if msg.Key != "" {
			byKey[msg.Key] = msg
		}
	}
	var unknownVars, unknownKeys []string
	for _, u := range all {
		if u.key != "" {
			if _, ok := byKey[u.key]; !ok {
				unknownKeys = append(unknownKeys, fmt.Sprintf("%s:%d unknown message key %s", u.file, u.line, u.key))
			}
			continue
		}
		if _, ok := byName[u.name]; !ok {
			unknownVars = append(unknownVars, fmt.Sprintf("%s:%d unknown message variable %s", u.file, u.line, u.name))
		}
	}
	if len(unknownVars) > 0 || len(unknownKeys) > 0 {
		sort.Strings(unknownVars)
		sort.Strings(unknownKeys)
		return nil, unknownUsageError(append(unknownVars, unknownKeys...))
	}

	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin locations transaction: %w", err)
	}
	for _, file := range removed {
		if _, err := tx.Exec(`DELETE FROM message_locations WHERE file = ?`, file); err != nil {
			_ = tx.Rollback()
			return nil, fmt.Errorf("delete locations for %s: %w", file, err)
		}
		if _, err := tx.Exec(`DELETE FROM indexed_files WHERE file = ?`, file); err != nil {
			_ = tx.Rollback()
			return nil, fmt.Errorf("delete indexed file %s: %w", file, err)
		}
	}
	insertStmt, err := tx.Prepare(`INSERT OR REPLACE INTO message_locations(tag, variable, source, file, line, start_byte, end_byte) VALUES(?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("prepare locations insert: %w", err)
	}
	fileStmt, err := tx.Prepare(`INSERT OR REPLACE INTO indexed_files(file, sha256, size, mtime_ns, scanned_at) VALUES(?, ?, ?, ?, ?)`)
	if err != nil {
		_ = insertStmt.Close()
		_ = tx.Rollback()
		return nil, fmt.Errorf("prepare indexed files upsert: %w", err)
	}
	scannedAt := time.Now().UTC().Format(time.RFC3339)
	files := make([]string, 0, len(changed))
	for file := range changed {
		files = append(files, file)
	}
	sort.Strings(files)
	for _, file := range files {
		change := changed[file]
		if change.parse {
			if _, err := tx.Exec(`DELETE FROM message_locations WHERE file = ?`, file); err != nil {
				_ = insertStmt.Close()
				_ = fileStmt.Close()
				_ = tx.Rollback()
				return nil, fmt.Errorf("clear locations for %s: %w", file, err)
			}
			for _, u := range change.usages {
				var variable string
				var msg ManifestMessage
				if u.key != "" {
					msg = byKey[u.key]
					variable = semanticKeyUsagePrefix + u.key
				} else {
					msg = byName[u.name]
					variable = u.name
				}
				if _, err := insertStmt.Exec(msg.Tag, variable, msg.Source, u.file, u.line, u.startByte, u.endByte); err != nil {
					_ = insertStmt.Close()
					_ = fileStmt.Close()
					_ = tx.Rollback()
					return nil, fmt.Errorf("insert location %s:%d: %w", u.file, u.line, err)
				}
			}
		}
		if _, err := fileStmt.Exec(file, change.hash, change.size, change.mtimeNs, scannedAt); err != nil {
			_ = insertStmt.Close()
			_ = fileStmt.Close()
			_ = tx.Rollback()
			return nil, fmt.Errorf("upsert indexed file %s: %w", file, err)
		}
	}
	if err := insertStmt.Close(); err != nil {
		_ = fileStmt.Close()
		_ = tx.Rollback()
		return nil, fmt.Errorf("close locations statement: %w", err)
	}
	if err := fileStmt.Close(); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("close indexed files statement: %w", err)
	}
	if _, err := tx.Exec(`INSERT OR REPLACE INTO index_meta(key, value) VALUES(?, ?)`, "semantic_keys", wantKeyFingerprint); err != nil {
		_ = tx.Rollback()
		return nil, fmt.Errorf("update locations metadata: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit locations database: %w", err)
	}
	sortVarUsages(all)
	return all, nil
}

// Locations queries the SQLite variable-location index maintained by Update.
// It returns rows ordered by file, line, byte offset and tag; an empty filter
// returns all known usages. Each row carries the 1-based line and the 0-based
// [start_byte, end_byte) offsets of the `i18n.VarName` selector or semantic
// key string literal for direct edits. If the index has not been created yet, it returns an error instructing
// the caller to run "ain update".
func (m *Manager) Locations(filter LocationFilter) ([]LocationRow, error) {
	if m.locationsDBDisabled() {
		return nil, fmt.Errorf("locations index is disabled (locations_db: none)")
	}
	path := m.locationsDBPath()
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

// semanticKeySetFingerprint identifies the semantic-key set and extraction
// version used when parsing semantic-key literals. It is stored in index_meta
// so a changed manifest key set (or upgrade from an older index without this
// metadata) forces a full reparse and refreshes cached key rows.
func semanticKeySetFingerprint(doc Manifest) string {
	byKey := map[string]ManifestMessage{}
	keys := make([]string, 0, len(doc.Messages))
	for _, msg := range doc.Messages {
		if msg.Key != "" {
			byKey[msg.Key] = msg
			keys = append(keys, msg.Key)
		}
	}
	sort.Strings(keys)
	h := sha256.New()
	h.Write([]byte("semantic-keys-v2\x00"))
	for _, key := range keys {
		msg := byKey[key]
		// Include tag and canonical source because cached key rows store both
		// and a slot/manifest edit can move a key to a new tag.
		_, _ = fmt.Fprintf(h, "%d:%s\x00%d:%s\x00%d:%s\x00", len(key), key, len(msg.Tag), msg.Tag, len(msg.Source), msg.Source)
	}
	return hex.EncodeToString(h.Sum(nil))
}
