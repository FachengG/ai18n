package core

import (
	"os"
	"sort"
	"strings"

	"github.com/FachengG/handyid"
)

// DisplaySeed returns a concise display form of a catalog seed: seeds longer
// than 40 Unicode code points (not grapheme clusters) are shortened to their
// first 12 code points plus "...", while shorter seeds are returned
// unchanged. Slicing is rune/code-point based so multi-byte UTF-8
// seeds never produce invalid text; combining marks or emoji ZWJ sequences
// may split between code points while remaining valid UTF-8. JSON reports
// always include both the full seed and this display field (seed_display).
func DisplaySeed(seed string) string {
	runes := []rune(seed)
	if len(runes) <= 40 {
		return seed
	}
	return string(runes[:12]) + "..."
}

// SeedInfo describes the effective handyid encoding configuration of a
// catalog seed for read-only diagnostics. Structured Seeds report their
// embedded profile/features/length bounds; legacy seeds use the default basic
// format v1 (4..12 characters, no checksum or readability). Kind is
// "structured", "legacy", or "invalid" (both Kind and Profile are empty for an
// empty seed).
type SeedInfo struct {
	Kind          string `json:"seed_kind"`
	Profile       string `json:"seed_profile"`
	MinLength     int    `json:"seed_min_length"`
	MaxLength     int    `json:"seed_max_length"`
	Checksum      bool   `json:"seed_checksum"`
	Readability   bool   `json:"seed_readability"`
	Cryptographic bool   `json:"seed_cryptographic"`
}

// InspectSeed decodes seed metadata for diagnostics without exposing random
// material. It never errors: invalid seeds report Kind/Profile "invalid" and
// an empty seed reports zero values.
func InspectSeed(seed string) SeedInfo {
	if seed == "" {
		return SeedInfo{}
	}
	if strings.TrimSpace(seed) == "" {
		return SeedInfo{Kind: "invalid", Profile: "invalid"}
	}
	if handyid.IsStructuredSeed(seed) {
		parsed, err := handyid.ParseStructuredSeed(seed)
		if err != nil {
			return SeedInfo{Kind: "invalid", Profile: "invalid"}
		}
		if err := parsed.Verify(); err != nil {
			return SeedInfo{Kind: "invalid", Profile: "invalid"}
		}
		cfg := parsed.Configuration()
		info := SeedInfo{
			Kind:        "structured",
			Profile:     cfg.Profile,
			MinLength:   cfg.MinLength,
			MaxLength:   cfg.MaxLength,
			Checksum:    cfg.Features.Checksum.Enabled,
			Readability: cfg.Features.Readability.Enabled,
		}
		if cfg.Features.Cryptographic != nil {
			info.Cryptographic = cfg.Features.Cryptographic.Enabled
		}
		return info
	}
	generator, err := handyid.NewChecked(seed)
	if err != nil {
		return SeedInfo{Kind: "invalid", Profile: "invalid"}
	}
	format := generator.Format()
	return SeedInfo{
		Kind:      "legacy",
		Profile:   "basic",
		MinLength: format.MinLength,
		MaxLength: format.MaxLength,
	}
}

// DoctorReport summarizes catalog health for the read-only `ain doctor`
// command. It extends the fail-closed Check report with human-oriented layout
// and location-index details.
type DoctorReport struct {
	OK                    bool     `json:"ok"`
	Version               string   `json:"version"`
	Manifest              string   `json:"manifest"`
	SchemaVersion         int      `json:"schema_version,omitempty"`
	Seed                  string   `json:"seed"`
	SeedDisplay           string   `json:"seed_display"`
	SeedKind              string   `json:"seed_kind"`
	SeedProfile           string   `json:"seed_profile"`
	SeedMinLength         int      `json:"seed_min_length"`
	SeedMaxLength         int      `json:"seed_max_length"`
	SeedChecksum          bool     `json:"seed_checksum"`
	SeedReadability       bool     `json:"seed_readability"`
	SeedCryptographic     bool     `json:"seed_cryptographic"`
	SourceLocale          string   `json:"source_locale,omitempty"`
	Messages              int      `json:"messages"`
	Vars                  int      `json:"vars"`
	Usages                int      `json:"usages"`
	Used                  int      `json:"used"`
	FrontendUsages        int      `json:"frontend_usages,omitempty"`
	FrontendDynamicUsages int      `json:"frontend_dynamic_usages,omitempty"`
	FrontendUsed          int      `json:"frontend_used,omitempty"`
	Unused                int      `json:"unused"`
	Locales               []string `json:"locales"`
	Violations            []string `json:"violations"`
	LocationsDB           string   `json:"locations_db"`
	LocationsDBExists     bool     `json:"locations_db_exists"`
	Hints                 []string `json:"hints,omitempty"`
}

// Doctor performs read-only catalog diagnostics without modifying any file.
// It reports manifest metadata, check violations, locale/index status, and
// actionable hints for common human workflow issues.
func (m *Manager) Doctor() DoctorReport {
	report := DoctorReport{
		Version:     m.generatorVersion(),
		Manifest:    m.manifestPath(),
		Locales:     []string{},
		Violations:  []string{},
		LocationsDB: m.locationsDBPath(),
	}
	if strings.TrimSpace(report.LocationsDB) != "" {
		if _, err := os.Stat(report.LocationsDB); err == nil {
			report.LocationsDBExists = true
		}
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		report.Violations = append(report.Violations, err.Error())
	} else {
		report.SchemaVersion = doc.SchemaVersion
		report.Seed = doc.Seed
		report.SeedDisplay = DisplaySeed(doc.Seed)
		seedInfo := InspectSeed(doc.Seed)
		report.SeedKind = seedInfo.Kind
		report.SeedProfile = seedInfo.Profile
		report.SeedMinLength = seedInfo.MinLength
		report.SeedMaxLength = seedInfo.MaxLength
		report.SeedChecksum = seedInfo.Checksum
		report.SeedReadability = seedInfo.Readability
		report.SeedCryptographic = seedInfo.Cryptographic
		report.SourceLocale = doc.SourceLocale
		report.Messages = len(doc.Messages)
	}
	check, checkErr := m.Check()
	if checkErr != nil {
		report.Violations = append(report.Violations, checkErr.Error())
	} else {
		if len(check.Locales) > 0 {
			report.Locales = append([]string(nil), check.Locales...)
		}
		report.Vars = check.Vars
		report.Usages = check.Usages
		report.Used = check.Used
		report.FrontendUsages = check.FrontendUsages
		report.FrontendDynamicUsages = check.FrontendDynamicUsages
		report.FrontendUsed = check.FrontendUsed
		report.Unused = check.Unused
		report.Violations = append(report.Violations, check.Violations...)
	}
	report.OK = len(report.Violations) == 0
	seenHint := map[string]bool{}
	addHint := func(h string) {
		if h != "" && !seenHint[h] {
			seenHint[h] = true
			report.Hints = append(report.Hints, h)
		}
	}
	joined := strings.Join(report.Violations, "\n")
	if strings.Contains(joined, "duplicate manifest message") {
		addHint("Resolve duplicate sources with distinct --context values or unique --key identifiers, then run ain update.")
	}
	if strings.Contains(joined, "is stale or missing") {
		addHint("Run ain update (or ain generate) and commit the regenerated files.")
	}
	if strings.Contains(joined, "unknown message variable") || strings.Contains(joined, "must use a generated message variable") {
		addHint("Fix raw or stale Go i18n.M references to use generated i18n.EN_* variables.")
	}
	if strings.Contains(joined, "missing tag") || strings.Contains(joined, "empty translation") {
		addHint("Run ain missing to list untranslated tags; fill them with ain set, edit CSV/TSV via export/import, or use ain add --batch-file.")
	}
	if strings.Contains(joined, "producer signature") {
		addHint("Handyid producer-signature Structured Seeds are not supported for ai18n catalog tags; generate an unsigned handyid Structured Seed (omit Options.Signature).")
	}
	if strings.Contains(joined, "manifest seed") || strings.Contains(joined, "does not match the sequential slot") || strings.Contains(joined, "invalid message tag") {
		addHint("Check manifest.json seed and message order against version control; changing or losing the seed resets every tag.")
	}
	if report.LocationsDB == "" {
		addHint("The SQLite location index is disabled (locations_db: none).")
	} else if !report.LocationsDBExists && report.Messages > 0 {
		addHint("Run ain update to build the optional SQLite location index, or set locations_db to a gitignored path if you do not commit it.")
	}
	if report.Unused > 0 {
		addHint("Some messages have no statically known references. Verify frontend-only messages, dynamic key allowlists/string metadata, or adjust frontend_source_dirs/go_source_dirs/ignore so valid references are scanned.")
	}
	sort.Strings(report.Hints)
	return report
}
