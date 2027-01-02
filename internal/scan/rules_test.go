package scan

import (
	"strings"
	"testing"
)

func TestRulesRegistryConsistent(t *testing.T) {
	if len(Rules) == 0 {
		t.Fatal("Rules registry is empty")
	}
	ids := map[string]bool{}
	kinds := map[string]bool{}
	for _, rule := range Rules {
		if strings.TrimSpace(rule.ID) == "" || strings.TrimSpace(rule.Kind) == "" || strings.TrimSpace(rule.Summary) == "" {
			t.Errorf("rule has empty metadata: %+v", rule)
		}
		if ids[rule.ID] {
			t.Errorf("duplicate rule ID %q", rule.ID)
		}
		ids[rule.ID] = true
		if kinds[rule.Kind] {
			t.Errorf("duplicate rule kind %q", rule.Kind)
		}
		kinds[rule.Kind] = true
		if rule.Severity != "warning" && rule.Severity != "error" {
			t.Errorf("rule %q has invalid severity %q", rule.ID, rule.Severity)
		}
		if got, ok := RuleByKind(rule.Kind); !ok || got != rule {
			t.Errorf("RuleByKind(%q) = %+v, %v; want %+v", rule.Kind, got, ok, rule)
		}
		wantSuppressible := rule.Severity == "warning" && rule.Kind != "raw_i18n_literal"
		if got := IsWarningKind(rule.Kind); got != wantSuppressible {
			t.Errorf("IsWarningKind(%q) = %v, want %v", rule.Kind, got, wantSuppressible)
		}
	}
	// Guard that the JS/TS/Vue rule constants stay registered in the same
	// single-source registry as the catalog heuristic rules.
	for _, kind := range []string{
		KindJSLanguageTernary,
		KindJSLanguageMap,
		KindJSLanguageBranch,
		KindJSXText,
		KindJSXAttribute,
		KindJSStringAssignment,
		KindJSDialog,
		KindJSToastMessage,
		KindJSParseError,
	} {
		if _, ok := RuleByKind(kind); !ok {
			t.Errorf("JS rule kind %q is not registered in Rules", kind)
		}
	}
	if _, ok := RuleByKind("raw_i18n_literal"); !ok {
		t.Error("raw_i18n_literal error rule is not registered in Rules")
	}
	if IsWarningKind("raw_i18n_literal") {
		t.Error("raw_i18n_literal errors must not be suppressible")
	}
}
