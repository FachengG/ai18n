package catalog

import "github.com/FachengG/ai18n/internal/doctor"

// Doctor report types and pure diagnostics helpers live in internal/doctor.

type DoctorReport = doctor.DoctorReport
type SeedInfo = doctor.SeedInfo

const minTombstoneSchemaVersion = doctor.MinTombstoneSchemaVersion
const minSchema3Version = doctor.MinSchema3Version

// DisplaySeed returns the concise human display form of a catalog seed.
func DisplaySeed(seed string) string { return doctor.DisplaySeed(seed) }

// InspectSeed decodes read-only Basic seed diagnostics.
func InspectSeed(seed string) SeedInfo { return doctor.InspectSeed(seed) }

func versionBaseToken(version string) string { return doctor.VersionBaseToken(version) }

func versionBaseLess(a, b string) bool { return doctor.VersionBaseLess(a, b) }

func targetOutputDirectory(target CodegenTarget) string {
	return doctor.TargetOutputDirectory(target)
}
