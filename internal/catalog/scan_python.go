package catalog

import (
	"regexp"

	scantext "github.com/FachengG/ai18n/internal/scan/text"
)

func scanPythonFile(rel, text string, ignoredLine func(int) bool, add func(ScanFinding), report *ScanReport) {
	patterns := []struct {
		re   *regexp.Regexp
		kind string
	}{
		{scanPythonRaise, "python_error_text"},
		{scanPythonMessage, "python_response_message"},
		{scanPythonAbort, "python_http_error"},
	}
	for _, pat := range patterns {
		for _, loc := range pat.re.FindAllStringSubmatchIndex(text, -1) {
			line := lineAt(text, loc[0])
			if ignoredLine(line) {
				report.noteIgnoredLine()
				continue
			}
			value, start, end := firstCapture(text, loc)
			if !looksLikeUserText(value) || looksLikeCode(value) {
				continue
			}
			add(ScanFinding{
				Severity: "warning", File: rel, Line: line, StartByte: start, EndByte: end, Kind: pat.kind, Text: value,
				Message:    "potential hardcoded user-facing text",
				Suggestion: "ain add " + scantext.ShellQuote(value),
			})
		}
	}
}
