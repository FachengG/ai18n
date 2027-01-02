package catalog

import (
	"strings"
	"testing"

	"github.com/FachengG/ai18n/internal/scan"
)

// TestScannerFindingKindsRegistered runs the Go, Python and Swift heuristic
// scanners over fixtures that trigger every catalog-emitted rule kind and
// verifies each emitted finding is registered in internal/scan.Rules with the
// same severity and suppression rules. Every non-JS rule registered in
// scan.Rules must be exercised so newly added rules cannot bypass this check.
func TestScannerFindingKindsRegistered(t *testing.T) {
	goSource := `package main
func handler(w http.ResponseWriter) {
	i18n.M("raw literal")
	errors.New("something went wrong")
	http.Error(w, "not allowed here", 403)
	_ = gin.H{"message": "saved successfully"}
	_ = ` + "`<html><body><p>Hello world</p></body></html>`" + `
}
`
	pythonSource := `raise ValueError("Input value is invalid")
flash("Saved successfully")
abort(400, description="Request body is invalid")
`
	swiftSource := `Text("Hello from SwiftUI")
title = "Settings"
I18n.t("Literal user facing text")
enum AppError: LocalizedError {
    var errorDescription: String? { return "Something failed badly" }
}
Text("Welcome \(name)")
let raw = """
Multiline user copy line
"""
`
	cases := []struct {
		name string
		run  func(add func(ScanFinding), report *ScanReport)
	}{
		{
			name: "go",
			run: func(add func(ScanFinding), report *ScanReport) {
				scanGoFile("fixture.go", goSource, func(int) bool { return false }, add, report)
			},
		},
		{
			name: "python",
			run: func(add func(ScanFinding), report *ScanReport) {
				scanPythonFile("fixture.py", pythonSource, func(int) bool { return false }, add, report)
			},
		},
		{
			name: "swift",
			run: func(add func(ScanFinding), report *ScanReport) {
				scanSwiftFile("fixture.swift", swiftSource, func(int) bool { return false }, add, report, true)
			},
		},
	}

	seen := map[string]bool{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := &ScanReport{}
			var findings []ScanFinding
			tc.run(func(f ScanFinding) { findings = append(findings, f) }, report)
			if len(findings) == 0 {
				t.Fatal("fixture emitted no findings")
			}
			for _, f := range findings {
				seen[f.Kind] = true
				rule, ok := scan.RuleByKind(f.Kind)
				if !ok {
					t.Errorf("emitted kind %q is not registered in scan.Rules", f.Kind)
					continue
				}
				if f.Severity != rule.Severity {
					t.Errorf("kind %q emitted as %s but registered as %s", f.Kind, f.Severity, rule.Severity)
				}
				if got, want := scan.IsWarningKind(f.Kind), f.Severity == "warning"; got != want {
					t.Errorf("IsWarningKind(%q) = %v, want %v", f.Kind, got, want)
				}
			}
		})
	}

	for _, rule := range scan.Rules {
		if strings.HasPrefix(rule.ID, "js.") {
			// JS/TS/Vue rules are emitted by internal/scan/js and covered by
			// its corpus tests; this test covers catalog scanner emitters.
			continue
		}
		if !seen[rule.Kind] {
			t.Errorf("registered rule %s (%s) was not emitted by any scanner fixture", rule.ID, rule.Kind)
		}
	}
}
