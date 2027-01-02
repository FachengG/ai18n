//go:build js && wasm

package catalog

// runJSScanAST is unavailable in the WASM build so the parser dependency stays
// out of the npm/WebAssembly artifact.
func runJSScanAST(rel, ext, text string, opts jsScanOptions, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
}
