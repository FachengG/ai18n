package catalog

type jsScanOptions struct {
	MixedUnitsAdd        []string
	MixedUnitsRemove     []string
	CopyAttributesAdd    []string
	CopyAttributesRemove []string
}

func (m *Manager) jsScanOptions() jsScanOptions {
	return jsScanOptions{
		MixedUnitsAdd:        m.ScanMixedUnitsAdd,
		MixedUnitsRemove:     m.ScanMixedUnitsRemove,
		CopyAttributesAdd:    m.ScanCopyAttributesAdd,
		CopyAttributesRemove: m.ScanCopyAttributesRemove,
	}
}

// scanJSFile runs the parser-backed scanner for JS/TS/JSX/TSX and Vue files.
// The scanner implementation lives in internal/scan; runJSScanAST is build-tag
// isolated so the parser dependency never reaches the WASM bridge.
func scanJSFile(rel, ext, text string, opts jsScanOptions, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	runJSScanAST(rel, ext, text, opts, ignoredLine, add, report)
}
