// Package scan is the parser-backed analysis engine for ai18n.
//
// It turns source files into a small set of language-level facts (bindings,
// locale subjects, locale containers) and evaluates declarative rules over
// those facts. The JS/TS/JSX/TSX/Vue rules in internal/scan/js are the only
// JS-family scanner; a source unit that cannot be parsed yields a
// js_parse_error warning for that unit instead of findings from it, while
// other valid units in the same Vue file may still produce findings.
package scan

// Finding is one scanner result. Field names and JSON tags match
// catalog.ScanFinding so the CLI report stays byte-compatible.
type Finding struct {
	Severity   string `json:"severity"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	StartByte  int    `json:"start_byte"`
	EndByte    int    `json:"end_byte"`
	Kind       string `json:"kind"`
	Text       string `json:"text"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
}

// Warning kinds emitted by the JS/TS/Vue scanner rules.
const (
	KindJSLanguageTernary  = "js_language_ternary"
	KindJSLanguageMap      = "js_language_map"
	KindJSLanguageBranch   = "js_language_branch"
	KindJSXText            = "jsx_text"
	KindJSXAttribute       = "jsx_attribute"
	KindJSStringAssignment = "js_string_assignment"
	KindJSDialog           = "js_dialog"
	KindJSToastMessage     = "js_toast_message"
	KindJSParseError       = "js_parse_error"
)
