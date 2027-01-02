package catalog

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strings"
)

// TableReport summarizes ExportTable.
type TableReport struct {
	Path    string   `json:"path"`
	Rows    int      `json:"rows"`
	Locales []string `json:"locales"`
}

// ImportTableReport summarizes ImportTable.
type ImportTableReport struct {
	Path           string   `json:"path"`
	Rows           int      `json:"rows"`
	Changed        int      `json:"changed"`
	Locales        []string `json:"locales"`
	IgnoredColumns []string `json:"ignored_columns"`
}

// ExportTable writes a complete translation table: tag, variable and one
// column per locale (in sorted locale order). Paths ending in .tsv are written
// tab-separated; all others are UTF-8 CSV. The file is suitable for
// spreadsheet editing or agent-assisted translation review.
func (m *Manager) ExportTable(path string) (TableReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return TableReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return TableReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return TableReport{}, err
	}
	names := make([]string, 0, len(locales))
	for name := range locales {
		names = append(names, name)
	}
	sort.Strings(names)
	file, err := os.Create(path)
	if err != nil {
		return TableReport{}, err
	}
	w := csv.NewWriter(file)
	if strings.HasSuffix(strings.ToLower(path), ".tsv") {
		w.Comma = '\t'
	}
	header := append([]string{"tag", "variable", "source"}, names...)
	if err := w.Write(header); err != nil {
		_ = file.Close()
		return TableReport{}, err
	}
	rows := 0
	for _, msg := range doc.Messages {
		row := []string{msg.Tag, messageVarNameForMessage(doc, msg, m.KeyMaxLength), msg.Source}
		for _, name := range names {
			value := locales[name][msg.Tag]
			if name == doc.SourceLocale && value == "" {
				value = msg.Source
			}
			row = append(row, value)
		}
		if err := w.Write(row); err != nil {
			_ = file.Close()
			return TableReport{}, err
		}
		rows++
	}
	w.Flush()
	if err := w.Error(); err != nil {
		_ = file.Close()
		return TableReport{}, err
	}
	if err := file.Close(); err != nil {
		return TableReport{}, err
	}
	return TableReport{Path: path, Rows: rows, Locales: names}, nil
}

// ImportTable reads a CSV/TSV translation table produced by ExportTable (after
// human or AI editing) and updates the matching locale files. Unknown locale
// columns are ignored and reported; tags must already exist in the manifest.
func (m *Manager) ImportTable(path string) (ImportTableReport, error) {
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return ImportTableReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return ImportTableReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	file, err := os.Open(path)
	if err != nil {
		return ImportTableReport{}, err
	}
	defer func() { _ = file.Close() }()
	r := csv.NewReader(file)
	r.FieldsPerRecord = -1
	if strings.HasSuffix(strings.ToLower(path), ".tsv") {
		r.Comma = '\t'
	}
	records, err := r.ReadAll()
	if err != nil {
		return ImportTableReport{}, fmt.Errorf("read table: %w", err)
	}
	if len(records) == 0 {
		return ImportTableReport{}, fmt.Errorf("table is empty")
	}
	header := records[0]
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\ufeff")
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return ImportTableReport{}, err
	}
	colIndex := map[string]int{}
	tagCol := -1
	sourceCol := -1
	seenCols := map[string]bool{}
	var ignored []string
	seenIgnored := map[string]bool{}
	for i, raw := range header {
		name := strings.TrimSpace(raw)
		lower := strings.ToLower(name)
		if name == "" {
			continue
		}
		if lower == "tag" {
			if tagCol >= 0 {
				return ImportTableReport{}, fmt.Errorf("duplicate tag column")
			}
			tagCol = i
			continue
		}
		if lower == "source" {
			if sourceCol >= 0 {
				return ImportTableReport{}, fmt.Errorf("duplicate source column")
			}
			sourceCol = i
			continue
		}
		if lower == "variable" || lower == "key" {
			continue
		}
		if _, ok := locales[name]; ok {
			if seenCols[name] {
				return ImportTableReport{}, fmt.Errorf("duplicate locale column %q", name)
			}
			seenCols[name] = true
			colIndex[name] = i
		} else if !seenIgnored[name] {
			seenIgnored[name] = true
			ignored = append(ignored, name)
		}
	}
	if tagCol < 0 {
		return ImportTableReport{}, fmt.Errorf("table header must contain a tag column")
	}
	byTag := make(map[string]ManifestMessage, len(doc.Messages))
	for _, msg := range doc.Messages {
		byTag[msg.Tag] = msg
	}
	var localeCols []string
	for key := range colIndex {
		localeCols = append(localeCols, key)
	}
	sort.Strings(localeCols)
	sort.Strings(ignored)
	if len(localeCols) == 0 {
		return ImportTableReport{}, fmt.Errorf("table has no matching locale columns")
	}
	changedByLocale := map[string]bool{}
	changed := 0
	rows := 0
	seenTags := map[string]bool{}
	for lineNo, record := range records[1:] {
		line := lineNo + 2
		if tagCol >= len(record) {
			continue
		}
		tag := strings.TrimSpace(record[tagCol])
		if tag == "" {
			continue
		}
		if seenTags[tag] {
			return ImportTableReport{}, fmt.Errorf("line %d: duplicate message tag %q", line, tag)
		}
		seenTags[tag] = true
		msg, ok := byTag[tag]
		if !ok {
			return ImportTableReport{}, fmt.Errorf("line %d: unknown message tag %q", line, tag)
		}
		if sourceCol >= 0 && sourceCol < len(record) {
			source := record[sourceCol]
			if source != "" && source != msg.Source {
				return ImportTableReport{}, fmt.Errorf("line %d: source column does not match canonical source for tag %s", line, tag)
			}
		}
		rows++
		for _, locale := range localeCols {
			idx := colIndex[locale]
			if idx >= len(record) {
				continue
			}
			value := record[idx]
			if strings.TrimSpace(value) == "" {
				continue
			}
			if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, value, m.placeholderOrder()); reason != "" {
				return ImportTableReport{}, fmt.Errorf("line %d: %s tag %s: %s", line, locale, tag, reason)
			}
			if locales[locale][tag] != value {
				locales[locale][tag] = value
				changedByLocale[locale] = true
				changed++
			}
		}
	}
	for locale := range changedByLocale {
		if err := m.writeLocale(locale, locales[locale]); err != nil {
			return ImportTableReport{}, err
		}
	}
	if changed > 0 {
		if err := m.syncGeneratedGo(doc); err != nil {
			return ImportTableReport{}, err
		}
		if _, err := m.generateTargets(); err != nil {
			return ImportTableReport{}, err
		}
	}
	return ImportTableReport{Path: path, Rows: rows, Changed: changed, Locales: localeCols, IgnoredColumns: ignored}, nil
}
