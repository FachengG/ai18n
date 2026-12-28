package tests

import (
	"path/filepath"
	"strings"
	"testing"

	ai18n "github.com/FachengG/ai18n"
)

func TestV117ScannerSkipsCodeAndPreText(t *testing.T) {
	root := libNewRoot(t)
	m := ai18n.New(root)
	m.ScanDirs = []string{"frontend/src"}
	libWriteFile(t, filepath.Join(root, "frontend", "src", "View.vue"), `<template>
  <p>Save changes</p>
  <code>POST</code>
  <pre>curl -X POST https://example.test/api</pre>
  <code>YYYY-MM-DD</code>
</template>
`)
	report, err := m.Scan()
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range report.Warnings {
		if strings.Contains(w.File, "View.vue") && strings.Contains(w.Text, "POST") {
			t.Fatalf("code/pre content was reported as hardcoded copy: %+v", w)
		}
	}
	found := false
	for _, w := range report.Warnings {
		if strings.Contains(w.Text, "Save changes") {
			found = true
		}
	}
	if !found {
		t.Fatalf("real hardcoded copy not reported: %+v", report.Warnings)
	}
}
