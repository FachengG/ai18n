package catalog

import "github.com/FachengG/ai18n/internal/config"

// Project configuration types and file helpers live in internal/config; the
// catalog re-exports the established API through type aliases and wrappers.

const ConfigFile = config.ConfigFile

var ConfigCandidates = config.ConfigCandidates

type CodegenTarget = config.CodegenTarget
type MessageKeysList = config.MessageKeysList
type Config = config.Config

// FindConfig returns the first existing project configuration file under root.
func FindConfig(root string) (string, bool) {
	return config.FindConfig(root)
}

// LoadConfig reads and validates a project configuration file.
func LoadConfig(path string) (Config, error) {
	return config.LoadConfig(path)
}

// SaveConfig validates and writes a project configuration file.
func SaveConfig(path string, cfg Config) error {
	return config.SaveConfig(path, cfg)
}

func validateConfig(cfg Config) error {
	return config.Validate(cfg)
}

func validLocaleTag(locale string) bool {
	return config.ValidLocaleTag(locale)
}
