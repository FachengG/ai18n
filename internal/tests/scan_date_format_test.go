package tests

import (
	"path/filepath"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestScanIgnoresDateTimeFormatTokens(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.ScanDirs = []string{"frontend/src"}
	libWriteFile(t, filepath.Join(root, "frontend", "src", "View.vue"), `<template>
  <UiInput placeholder="YYYY-MM-DD" />
  <UiInput placeholder="MM/YY" />
  <UiInput placeholder="YYYY-MM" />
  <UiInput placeholder="HH:mm:ss" />
  <UiInput placeholder="YYYY年MM月" />
  <div title="Save changes">Save changes</div>
</template>
`)
	report, err := m.Scan()
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	for _, warning := range report.Warnings {
		switch warning.Text {
		case "YYYY-MM-DD", "MM/YY", "YYYY-MM", "HH:mm:ss", "YYYY年MM月":
			t.Fatalf("date/time format token %q reported as copy: %+v", warning.Text, warning)
		}
	}
	foundCopy := false
	for _, warning := range report.Warnings {
		if warning.Text == "Save changes" {
			foundCopy = true
		}
	}
	if !foundCopy {
		t.Fatalf("real hardcoded copy warning missing: %+v", report.Warnings)
	}
}
