// Package doctor holds read-only catalog diagnostic report types and pure
// seed/version/target-path helpers used by the catalog's Doctor method.
package doctor

import (
	"path/filepath"
	"strconv"
	"strings"

	"github.com/FachengG/ai18n/internal/codegen"
	"github.com/FachengG/ai18n/internal/config"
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
// catalog seed for read-only diagnostics. ai18n supports plain string seeds
// with handyid Basic format v1 (4..12 characters, no checksum, readability
// filtering, cryptographic mode, or signatures), so Checksum, Readability and
// Cryptographic are always false. Kind is "plain" or "invalid" (both Kind and
// Profile are empty for an empty seed).
type SeedInfo struct {
	Kind          string `json:"seed_kind"`
	Profile       string `json:"seed_profile"`
	MinLength     int    `json:"seed_min_length"`
	MaxLength     int    `json:"seed_max_length"`
	Checksum      bool   `json:"seed_checksum"`
	Readability   bool   `json:"seed_readability"`
	Cryptographic bool   `json:"seed_cryptographic"`
}

// InspectSeed decodes seed metadata for diagnostics. It never errors: invalid
// or unsupported (for example handyid Structured Seed) values report
// Kind/Profile "invalid" and an empty seed reports zero values.
func InspectSeed(seed string) SeedInfo {
	if seed == "" {
		return SeedInfo{}
	}
	info, err := handyid.InspectSeed(seed)
	if err != nil || !info.PlainReady {
		return SeedInfo{Kind: "invalid", Profile: "invalid"}
	}
	kind := string(info.Kind)
	if info.Kind == handyid.SeedKindLegacy {
		kind = "plain"
	}
	return SeedInfo{
		Kind:          kind,
		Profile:       info.Profile,
		MinLength:     info.MinLength,
		MaxLength:     info.MaxLength,
		Checksum:      info.Checksum,
		Readability:   info.Readability,
		Cryptographic: info.Cryptographic,
	}
}

// DoctorReport summarizes catalog health for the read-only `ain doctor`
// command. It extends the fail-closed Check report with human-oriented layout
// and location-index details.
type DoctorReport struct {
	OK                     bool     `json:"ok"`
	Version                string   `json:"version"`
	GeneratorVersion       string   `json:"generator_version"`
	GeneratorVersionSource string   `json:"generator_version_source"`
	CLIVersion             string   `json:"cli_version,omitempty"`
	GeneratedVersionPinned bool     `json:"generated_version_pinned"`
	Manifest               string   `json:"manifest"`
	SchemaVersion          int      `json:"schema_version,omitempty"`
	Seed                   string   `json:"seed"`
	SeedDisplay            string   `json:"seed_display"`
	SeedKind               string   `json:"seed_kind"`
	SeedProfile            string   `json:"seed_profile"`
	SeedMinLength          int      `json:"seed_min_length"`
	SeedMaxLength          int      `json:"seed_max_length"`
	SeedChecksum           bool     `json:"seed_checksum"`
	SeedReadability        bool     `json:"seed_readability"`
	SeedCryptographic      bool     `json:"seed_cryptographic"`
	SourceLocale           string   `json:"source_locale,omitempty"`
	Messages               int      `json:"messages"`
	Vars                   int      `json:"vars"`
	Usages                 int      `json:"usages"`
	Used                   int      `json:"used"`
	FrontendUsages         int      `json:"frontend_usages,omitempty"`
	FrontendDynamicUsages  int      `json:"frontend_dynamic_usages,omitempty"`
	FrontendUsed           int      `json:"frontend_used,omitempty"`
	Unused                 int      `json:"unused"`
	NonconformingKeyCount  int      `json:"nonconforming_key_count"`
	NonconformingKeys      []string `json:"nonconforming_keys"`
	Locales                []string `json:"locales"`
	Violations             []string `json:"violations"`
	LocationsDB            string   `json:"locations_db"`
	LocationsDBExists      bool     `json:"locations_db_exists"`
	Warnings               []string `json:"warnings,omitempty"`
	Hints                  []string `json:"hints,omitempty"`
}

// TargetOutputDirectory returns the directory associated with a codegen target
// output path, treating directory-style outputs (apple_strings) accordingly.
func TargetOutputDirectory(target config.CodegenTarget) string {
	output := strings.TrimSpace(target.Output)
	if output == "" {
		return ""
	}
	lang := strings.ToLower(strings.TrimSpace(target.Language))
	clean := filepath.Clean(output)
	if codegen.IsAppleStrings(lang) {
		hasPlaceholder := strings.Contains(output, "{locale}") || strings.Contains(output, "{locale_dir}")
		if hasPlaceholder {
			// Return the static directory prefix before the first dynamic path
			// segment (for example Resources from Resources/{locale_dir}.lproj/...).
			parts := strings.Split(filepath.ToSlash(clean), "/")
			kept := make([]string, 0, len(parts))
			for _, part := range parts {
				if strings.Contains(part, "{locale}") || strings.Contains(part, "{locale_dir}") {
					break
				}
				kept = append(kept, part)
			}
			if len(kept) == 0 {
				return "."
			}
			return filepath.FromSlash(strings.Join(kept, "/"))
		}
		if strings.HasSuffix(strings.ToLower(clean), ".strings") {
			return filepath.Dir(clean)
		}
		return clean
	}
	return filepath.Dir(clean)
}

// VersionBaseToken strips a leading "v", pre-release/pseudo-version suffixes
// and build metadata so a pinned release version can be compared with a local
// pseudo-version of the same release line (for example "1.2.0" and
// "v1.2.0-0.20261231052257-e8ed7c53f4d3").
func VersionBaseToken(version string) string {
	v := strings.TrimSpace(version)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	return v
}

// MinTombstoneSchemaVersion is the first schema with tombstone support.
const MinTombstoneSchemaVersion = "1.2.0"

// MinSchema3Version is the lowest version base after the published 1.2.0
// release; schema_version 3 (identifier_slug) was added after 1.2.0 shipped,
// so any pinned generated_version base at or before 1.2.0 may point at a
// binary that predates schema-3 support.
const MinSchema3Version = "1.2.1"

// VersionBaseLess reports whether base semver token a is numerically less than
// token b (for example "1.1.1" < "1.2.0"). Non-numeric inputs compare as equal
// (no warning) to avoid false positives.
func VersionBaseLess(a, b string) bool {
	pa := strings.Split(VersionBaseToken(a), ".")
	pb := strings.Split(VersionBaseToken(b), ".")
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(pa) {
			v, err := strconv.Atoi(pa[i])
			if err != nil {
				return false
			}
			av = v
		}
		if i < len(pb) {
			v, err := strconv.Atoi(pb[i])
			if err != nil {
				return false
			}
			bv = v
		}
		if av != bv {
			return av < bv
		}
	}
	return false
}
