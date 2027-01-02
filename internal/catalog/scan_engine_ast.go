//go:build !js || !wasm

package catalog

import jsengine "github.com/FachengG/ai18n/internal/scan/js"

// runJSScanAST runs the parser-backed JS/TS/JSX/TSX/Vue scanner. The WASM
// build uses scan_engine_stub.go instead so the parser tree is never linked
// into cmd/ai18n-wasm.
func runJSScanAST(rel, ext, text string, opts jsScanOptions, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	findings, err := jsengine.ScanFileWithOptions(rel, ext, text, jsengine.ScanOptions{
		MixedUnitsAdd:        opts.MixedUnitsAdd,
		MixedUnitsRemove:     opts.MixedUnitsRemove,
		CopyAttributesAdd:    opts.CopyAttributesAdd,
		CopyAttributesRemove: opts.CopyAttributesRemove,
	})
	if err != nil {
		return
	}
	for _, f := range findings {
		if ignoredLine(f.Line) {
			report.noteIgnoredLine()
			continue
		}
		add(ScanFinding{
			Severity:   f.Severity,
			File:       f.File,
			Line:       f.Line,
			StartByte:  f.StartByte,
			EndByte:    f.EndByte,
			Kind:       f.Kind,
			Text:       f.Text,
			Message:    f.Message,
			Suggestion: f.Suggestion,
		})
	}
}
