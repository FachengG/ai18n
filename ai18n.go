// Package ai18n maintains a tagged message catalog with a configurable
// canonical source locale, per-locale JSON translations, and generated message
// variables that give compile-time checking and IDE hover documentation across
// Go backends and React/Vue frontends.
package ai18n

import (
	"time"

	"github.com/FachengG/ai18n/internal/catalog"
)

// Public constants re-exported from the internal engine.
const (
	// DefaultSeed is the built-in stable seed used when no custom seed is
	// requested. It is stored in the manifest; changing it later would reset
	// every tag.
	DefaultSeed = catalog.DefaultSeed
	// ConfigFile is the conventional JSON config filename.
	ConfigFile = catalog.ConfigFile
	// DefaultWatchInterval is the default polling interval for Watch.
	DefaultWatchInterval = catalog.DefaultWatchInterval
	// MinWatchInterval is the smallest allowed Watch polling interval.
	MinWatchInterval = catalog.MinWatchInterval
	// MaxWatchInterval is the largest allowed Watch polling interval.
	MaxWatchInterval = catalog.MaxWatchInterval
)

// Public variables re-exported from the internal engine.

// SupportedCodegenLanguages returns the canonical list of codegen target
// languages accepted by Generate/GenerateFiles.
func SupportedCodegenLanguages() string { return catalog.SupportedCodegenLanguages() }

// SupportedCodegenLanguageAliases returns the accepted codegen target aliases.
func SupportedCodegenLanguageAliases() string { return catalog.SupportedCodegenLanguageAliases() }

var (
	// ConfigCandidates lists auto-discovered config filenames in priority
	// order.
	ConfigCandidates = catalog.ConfigCandidates
	// IgnoreFileNames lists per-directory ignore filenames honored by scanning,
	// watching, and the SQLite location index.
	IgnoreFileNames = catalog.IgnoreFileNames
)

// TagCodec encodes and decodes deterministic message tags for a seed.
type TagCodec = catalog.TagCodec

// ManifestMessage is one message entry in a manifest.
type ManifestMessage = catalog.ManifestMessage

// Manifest is the persisted catalog metadata, seed, and message entries.
type Manifest = catalog.Manifest

// MessageInfo describes a message returned by Manager.Add or AddMessage.
type MessageInfo = catalog.MessageInfo

// MessageInput describes a message for Manager.AddMessage.
type MessageInput = catalog.MessageInput

// MessageSelector selects one message for SetTranslationFor.
type MessageSelector = catalog.MessageSelector

// SearchResult is one match returned by Manager.Search.
type SearchResult = catalog.SearchResult

// ConvertReport summarizes Manager.Convert.
type ConvertReport = catalog.ConvertReport

// RenameMapping describes one legacy tag -> converted tag/new variable mapping.
type RenameMapping = catalog.RenameMapping

// ConvertOptions configures Manager.ConvertWithOptions.
type ConvertOptions = catalog.ConvertOptions

// SetSourceLocaleReport summarizes Manager.SetSourceLocale.
type SetSourceLocaleReport = catalog.SetSourceLocaleReport

// SetSourceLocaleOptions configures Manager.SetSourceLocaleWithOptions.
type SetSourceLocaleOptions = catalog.SetSourceLocaleOptions

// SourceLocaleMapping records one variable rename from source-locale promotion.
type SourceLocaleMapping = catalog.SourceLocaleMapping

// SourceLocaleRejection describes one message rejected while promoting a locale.
type SourceLocaleRejection = catalog.SourceLocaleRejection

// RemoveReport summarizes Manager.RemoveMessage / PruneUnusedMessages.
type RemoveReport = catalog.RemoveReport

// RemoveOptions configures Manager.RemoveMessageWithOptions.
type RemoveOptions = catalog.RemoveOptions

// RemoveMapping records one tag change caused by message removal.
type RemoveMapping = catalog.RemoveMapping

// EditSourceReport summarizes Manager.EditSource / EditMessage.
type EditSourceReport = catalog.EditSourceReport

// EditMessageOptions selects metadata updates for Manager.EditMessage.
type EditMessageOptions = catalog.EditMessageOptions

// MergeOptions configures Manager.MergeCatalog.
type MergeOptions = catalog.MergeOptions

// MergeReport summarizes Manager.MergeCatalog.
type MergeReport = catalog.MergeReport

// MergeTagChange records one tag mapping from Manager.MergeCatalog.
type MergeTagChange = catalog.MergeTagChange

// AddOptions controls AddMessageWithOptions and AddBatch.
type AddOptions = catalog.AddOptions

// AddBatchReport summarizes AddBatch results.
type AddBatchReport = catalog.AddBatchReport

// SourceCollision groups duplicate-source messages from AddBatch/migrate.
type SourceCollision = catalog.SourceCollision

// TranslationConflict reports conflicting translations within a source collision.
type TranslationConflict = catalog.TranslationConflict

// MessageMapping maps a semantic key to its generated tag and variable name.
type MessageMapping = catalog.MessageMapping

// MissingTranslation reports one untranslated message for a locale.
type MissingTranslation = catalog.MissingTranslation

// UpdateReport summarizes one Manager.Update run.
type UpdateReport = catalog.UpdateReport

// CheckReport summarizes Manager.Check validation results.
type CheckReport = catalog.CheckReport

// Manager operates on a repository root using the configured catalog layout.
type Manager = catalog.Manager

// Paths holds resolved manifest, locales directory, and Go output paths.
type Paths = catalog.Paths

// CodegenTarget configures one generated interface in a project config file.
type CodegenTarget = catalog.CodegenTarget

// MessageKeysList is a codegen message_keys filter value; configuration
// decoding accepts a comma-separated string or a YAML/JSON string list.
type MessageKeysList = catalog.MessageKeysList

// Config is the optional project configuration stored at <root>/.ai18n.json
// or any auto-discovered YAML/JSON file.
type Config = catalog.Config

// TableReport summarizes one Manager.ExportTable run.
type TableReport = catalog.TableReport

// ImportTableReport summarizes one Manager.ImportTable run.
type ImportTableReport = catalog.ImportTableReport

// CodegenOptions configures one-off code generation for a language target.
type CodegenOptions = catalog.CodegenOptions

// ScanFinding is one result from Manager.Scan.
type ScanFinding = catalog.ScanFinding

// ScanReport summarizes a hardcoded-copy scan.
type ScanReport = catalog.ScanReport

// LocationRow is one SQLite variable-location index row.
type LocationRow = catalog.LocationRow

// LocationFilter filters Manager.Locations query results.
type LocationFilter = catalog.LocationFilter

// DoctorReport summarizes read-only catalog diagnostics from Manager.Doctor.
type DoctorReport = catalog.DoctorReport

// RandomSeed generates a random plain seed string for handyid Basic mode
// (32 lowercase hexadecimal characters).
func RandomSeed() (string, error) { return catalog.RandomSeed() }

// DisplaySeed returns the concise human display form of a catalog seed.
// Seeds longer than 40 Unicode code points (not grapheme clusters) become
// their first 12 code points plus "..."; slicing is rune/code-point based so
// multi-byte UTF-8 is never split (combining marks/emoji ZWJ sequences may
// split between code points while remaining valid UTF-8). JSON reports always
// include both the full seed and this seed_display field.
func DisplaySeed(seed string) string { return catalog.DisplaySeed(seed) }

// SeedInfo describes the effective handyid encoding configuration of a seed.
type SeedInfo = catalog.SeedInfo

// InspectSeed decodes read-only Basic seed diagnostics.
func InspectSeed(seed string) SeedInfo { return catalog.InspectSeed(seed) }

// NewTagCodec builds a deterministic tag codec for seed.
func NewTagCodec(seed string) (*TagCodec, error) { return catalog.NewTagCodec(seed) }

// LocaleIdentifierCode maps a locale tag to its built-in identifier token.
func LocaleIdentifierCode(locale string) string { return catalog.LocaleIdentifierCode(locale) }

// MessageVarName builds the readable generated variable name for a message.
func MessageVarName(sourceLocale, source, tag string) string {
	return catalog.MessageVarName(sourceLocale, source, tag)
}

// New returns a Manager for root. Manager.StrictKeys defaults to false for
// backward compatibility (CLI runs default strict to true); set StrictKeys=true
// or load a config with strict_keys: true to enforce strict semantic-key
// validation in Go embedders. AddOptions.AllowLegacyKey remains the per-call
// migration escape hatch.
func New(root string) *Manager { return catalog.New(root) }

// FindConfig locates an auto-discovered config file under root.
func FindConfig(root string) (string, bool) { return catalog.FindConfig(root) }

// LoadConfig parses and validates a JSON or YAML config file.
func LoadConfig(path string) (Config, error) { return catalog.LoadConfig(path) }

// SaveConfig validates and writes a JSON or YAML config file.
func SaveConfig(path string, cfg Config) error { return catalog.SaveConfig(path, cfg) }

// ValidateWatchInterval checks that interval is within
// [MinWatchInterval, MaxWatchInterval].
func ValidateWatchInterval(interval time.Duration) error {
	return catalog.ValidateWatchInterval(interval)
}

// FormatScanFinding renders one ScanFinding as a single display line.
func FormatScanFinding(f ScanFinding) string { return catalog.FormatScanFinding(f) }

// MarshalManifestJSON serializes Manifest in its canonical JSON form.
func MarshalManifestJSON(doc Manifest) ([]byte, error) {
	return catalog.MarshalManifestJSON(doc)
}
