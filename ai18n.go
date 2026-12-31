// Package ai18n maintains a tagged message catalog with a configurable
// canonical source locale, per-locale JSON translations, and generated message
// variables that give compile-time checking and IDE hover documentation across
// Go backends and React/Vue frontends.
package ai18n

import (
	"time"

	"github.com/FachengG/ai18n/internal/core"
)

// Public constants re-exported from the internal engine.
const (
	// DefaultSeed is the built-in stable seed used when no custom seed is
	// requested. It is stored in the manifest; changing it later would reset
	// every tag.
	DefaultSeed = core.DefaultSeed
	// ConfigFile is the conventional JSON config filename.
	ConfigFile = core.ConfigFile
	// DefaultWatchInterval is the default polling interval for Watch.
	DefaultWatchInterval = core.DefaultWatchInterval
	// MinWatchInterval is the smallest allowed Watch polling interval.
	MinWatchInterval = core.MinWatchInterval
	// MaxWatchInterval is the largest allowed Watch polling interval.
	MaxWatchInterval = core.MaxWatchInterval
)

// Public variables re-exported from the internal engine.
var (
	// ConfigCandidates lists auto-discovered config filenames in priority
	// order.
	ConfigCandidates = core.ConfigCandidates
	// IgnoreFileNames lists per-directory ignore filenames honored by scanning,
	// watching, and the SQLite location index.
	IgnoreFileNames = core.IgnoreFileNames
)

// TagCodec encodes and decodes deterministic message tags for a seed.
type TagCodec = core.TagCodec

// ManifestMessage is one message entry in a manifest.
type ManifestMessage = core.ManifestMessage

// Manifest is the persisted catalog metadata, seed, and message entries.
type Manifest = core.Manifest

// MessageInfo describes a message returned by Manager.Add or AddMessage.
type MessageInfo = core.MessageInfo

// MessageInput describes a message for Manager.AddMessage.
type MessageInput = core.MessageInput

// MessageSelector selects one message for SetTranslationFor.
type MessageSelector = core.MessageSelector

// SearchResult is one match returned by Manager.Search.
type SearchResult = core.SearchResult

// ConvertReport summarizes Manager.Convert.
type ConvertReport = core.ConvertReport

// RenameMapping describes one legacy tag -> converted tag/new variable mapping.
type RenameMapping = core.RenameMapping

// ConvertOptions configures Manager.ConvertWithOptions.
type ConvertOptions = core.ConvertOptions

// SetSourceLocaleReport summarizes Manager.SetSourceLocale.
type SetSourceLocaleReport = core.SetSourceLocaleReport

// SetSourceLocaleOptions configures Manager.SetSourceLocaleWithOptions.
type SetSourceLocaleOptions = core.SetSourceLocaleOptions

// SourceLocaleMapping records one variable rename from source-locale promotion.
type SourceLocaleMapping = core.SourceLocaleMapping

// SourceLocaleRejection describes one message rejected while promoting a locale.
type SourceLocaleRejection = core.SourceLocaleRejection

// RemoveReport summarizes Manager.RemoveMessage / PruneUnusedMessages.
type RemoveReport = core.RemoveReport

// RemoveOptions configures Manager.RemoveMessageWithOptions.
type RemoveOptions = core.RemoveOptions

// RemoveMapping records one tag change caused by message removal.
type RemoveMapping = core.RemoveMapping

// EditSourceReport summarizes Manager.EditSource / EditMessage.
type EditSourceReport = core.EditSourceReport

// EditMessageOptions selects metadata updates for Manager.EditMessage.
type EditMessageOptions = core.EditMessageOptions

// MergeOptions configures Manager.MergeCatalog.
type MergeOptions = core.MergeOptions

// MergeReport summarizes Manager.MergeCatalog.
type MergeReport = core.MergeReport

// MergeTagChange records one tag mapping from Manager.MergeCatalog.
type MergeTagChange = core.MergeTagChange

// AddOptions controls AddMessageWithOptions and AddBatch.
type AddOptions = core.AddOptions

// AddBatchReport summarizes AddBatch results.
type AddBatchReport = core.AddBatchReport

// SourceCollision groups duplicate-source messages from AddBatch/migrate.
type SourceCollision = core.SourceCollision

// TranslationConflict reports conflicting translations within a source collision.
type TranslationConflict = core.TranslationConflict

// MessageMapping maps a semantic key to its generated tag and variable name.
type MessageMapping = core.MessageMapping

// MissingTranslation reports one untranslated message for a locale.
type MissingTranslation = core.MissingTranslation

// UpdateReport summarizes one Manager.Update run.
type UpdateReport = core.UpdateReport

// CheckReport summarizes Manager.Check validation results.
type CheckReport = core.CheckReport

// Manager operates on a repository root using the configured catalog layout.
type Manager = core.Manager

// Paths holds resolved manifest, locales directory, and Go output paths.
type Paths = core.Paths

// CodegenTarget configures one generated interface in a project config file.
type CodegenTarget = core.CodegenTarget

// MessageKeysList is a codegen message_keys filter value; configuration
// decoding accepts a comma-separated string or a YAML/JSON string list.
type MessageKeysList = core.MessageKeysList

// Config is the optional project configuration stored at <root>/.ai18n.json
// or any auto-discovered YAML/JSON file.
type Config = core.Config

// TableReport summarizes one Manager.ExportTable run.
type TableReport = core.TableReport

// ImportTableReport summarizes one Manager.ImportTable run.
type ImportTableReport = core.ImportTableReport

// CodegenOptions configures one-off code generation for a language target.
type CodegenOptions = core.CodegenOptions

// ScanFinding is one result from Manager.Scan.
type ScanFinding = core.ScanFinding

// ScanReport summarizes a hardcoded-copy scan.
type ScanReport = core.ScanReport

// LocationRow is one SQLite variable-location index row.
type LocationRow = core.LocationRow

// LocationFilter filters Manager.Locations query results.
type LocationFilter = core.LocationFilter

// DoctorReport summarizes read-only catalog diagnostics from Manager.Doctor.
type DoctorReport = core.DoctorReport

// RandomSeed generates a random plain seed string for handyid Basic mode
// (32 lowercase hexadecimal characters).
func RandomSeed() (string, error) { return core.RandomSeed() }

// DisplaySeed returns the concise human display form of a catalog seed.
// Seeds longer than 40 Unicode code points (not grapheme clusters) become
// their first 12 code points plus "..."; slicing is rune/code-point based so
// multi-byte UTF-8 is never split (combining marks/emoji ZWJ sequences may
// split between code points while remaining valid UTF-8). JSON reports always
// include both the full seed and this seed_display field.
func DisplaySeed(seed string) string { return core.DisplaySeed(seed) }

// SeedInfo describes the effective handyid encoding configuration of a seed.
type SeedInfo = core.SeedInfo

// InspectSeed decodes read-only Basic seed diagnostics.
func InspectSeed(seed string) SeedInfo { return core.InspectSeed(seed) }

// NewTagCodec builds a deterministic tag codec for seed.
func NewTagCodec(seed string) (*TagCodec, error) { return core.NewTagCodec(seed) }

// LocaleIdentifierCode maps a locale tag to its built-in identifier token.
func LocaleIdentifierCode(locale string) string { return core.LocaleIdentifierCode(locale) }

// MessageVarName builds the readable generated variable name for a message.
func MessageVarName(sourceLocale, source, tag string) string {
	return core.MessageVarName(sourceLocale, source, tag)
}

// New returns a Manager for root.
func New(root string) *Manager { return core.New(root) }

// FindConfig locates an auto-discovered config file under root.
func FindConfig(root string) (string, bool) { return core.FindConfig(root) }

// LoadConfig parses and validates a JSON or YAML config file.
func LoadConfig(path string) (Config, error) { return core.LoadConfig(path) }

// SaveConfig validates and writes a JSON or YAML config file.
func SaveConfig(path string, cfg Config) error { return core.SaveConfig(path, cfg) }

// ValidateWatchInterval checks that interval is within
// [MinWatchInterval, MaxWatchInterval].
func ValidateWatchInterval(interval time.Duration) error {
	return core.ValidateWatchInterval(interval)
}

// FormatScanFinding renders one ScanFinding as a single display line.
func FormatScanFinding(f ScanFinding) string { return core.FormatScanFinding(f) }

// MarshalManifestJSON serializes Manifest in its canonical JSON form.
func MarshalManifestJSON(doc Manifest) ([]byte, error) {
	return core.MarshalManifestJSON(doc)
}
