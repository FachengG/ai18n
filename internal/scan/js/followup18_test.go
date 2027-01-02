package js

import (
	"testing"

	"github.com/FachengG/ai18n/internal/scan"
)

func TestFollowup18VueRenderConcatTechnicalIdentifierFragments(t *testing.T) {
	src := `<template>
  <p>{{ 'row-' + item.id }}</p>
  <p :title="'row-' + item.id"></p>
  <p>{{ 'item-' + id }}</p>
  <p>{{ prefix + '-suffix' }}</p>
  <p>{{ ` + "`row-${id}`" + ` }}</p>
  <p :title="` + "`row-${id}`" + `"></p>
  <p>{{ 'Welcome, ' + name }}</p>
  <p>{{ 'Untitled ' + kind }}</p>
</template>
<script setup>
const item = { id: 1 }
const id = 1
const prefix = ''
const name = 'x'
const kind = 'y'
</script>
`
	fs, err := ScanFile("tech.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText || f.Kind == scan.KindJSXAttribute {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	for line := 2; line <= 7; line++ {
		if len(byLine[line]) != 0 {
			t.Errorf("line %d technical identifier fragment must be filtered, got %v", line, byLine[line])
		}
	}
	if got := byLine[8]; len(got) != 1 || got[0] != "Welcome, " {
		t.Errorf("line 8 texts = %v, want [Welcome, ]", got)
	}
	if got := byLine[9]; len(got) != 1 || got[0] != "Untitled " {
		t.Errorf("line 9 texts = %v, want [Untitled ]", got)
	}
}

func TestFollowup18VueTemplateLiteralTernaryInterpolation(t *testing.T) {
	src := `<template>
  <p>{{ ` + "`${cond ? 'Yes' : 'No'}`" + ` }}</p>
  <p>{{ ` + "`${cond ? 'Yes' : 'No'} items`" + ` }}</p>
  <p>{{ ` + "`Hello ${cond ? 'Yes' : 'No'}`" + ` }}</p>
  <p>{{ cond ? ` + "`Template Yes`" + ` : t('x.y') }}</p>
  <p>{{ ` + "`${cond ? 'SpTail' : 'NoTail'} `" + ` }}</p>
  <p>{{ ` + "` ${cond ? 'SpHead' : 'NoHead'}`" + ` }}</p>
</template>
<script setup>
const cond = true
</script>
`
	fs, err := ScanFile("mustache_tpl.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	if got := byLine[2]; len(got) != 2 || !containsAll(got, "Yes", "No") {
		t.Errorf("line 2 texts = %v, want nested ternary branches Yes/No (%+v)", got, fs)
	}
	if len(byLine[3]) == 0 {
		t.Errorf("line 3 interpolation template should retain a finding (%+v)", fs)
	}
	if len(byLine[4]) == 0 {
		t.Errorf("line 4 interpolation template should retain a finding (%+v)", fs)
	}
	if got := byLine[5]; len(got) != 1 || got[0] != "Template Yes" {
		t.Errorf("line 5 texts = %v, want [Template Yes]", got)
	}
	for line, wants := range map[int][]string{6: {"SpTail", "NoTail"}, 7: {"SpHead", "NoHead"}} {
		if got := byLine[line]; len(got) != 2 || !containsAll(got, wants...) {
			t.Errorf("line %d texts = %v, want %v (%+v)", line, got, wants, fs)
		}
	}
}

func TestFollowup18VueCodeSampleCopyStaysSkipped(t *testing.T) {
	src := `<template>
  <code>{{ cond ? 'Copied' : 'Copy' }}</code>
  <pre><span :title="cond ? 'PreYes' : 'PreNo'">{{ t('x.y') }}</span></pre>
  <p>{{ cond ? 'LiveYes' : 'LiveNo' }}</p>
</template>
<script setup>
const cond = true
</script>
`
	fs, err := ScanFile("code_sample.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	texts := map[string]int{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText || f.Kind == scan.KindJSXAttribute {
			texts[f.Text]++
		}
	}
	for _, unwanted := range []string{"Copied", "Copy", "PreYes", "PreNo"} {
		if texts[unwanted] != 0 {
			t.Errorf("code/pre sample copy %q reported: %+v", unwanted, fs)
		}
	}
	if texts["LiveYes"] != 1 || texts["LiveNo"] != 1 {
		t.Errorf("live text findings = %v, want LiveYes/LiveNo (%+v)", texts, fs)
	}
}

func TestFollowup18HealthFitnessUnitsFiltered(t *testing.T) {
	src := `<template>
  <p>{{ n }} mmHg</p>
  <p>{{ n }} rpm</p>
  <p>{{ n }} min/km</p>
  <p>{{ n }} spO2</p>
  <p>{{ n }} mL/kg/min</p>
  <p>{{ n }} mmol/L</p>
  <p>{{ n }} reps</p>
  <p>{{ n }} sets</p>
  <p>{{ n }} cm</p>
  <p>{{ n }} m</p>
  <p>{{ n }} g</p>
  <p>{{ n }} mL</p>
  <p>{{ n }} kcal</p>
  <p>{{ n }} ms</p>
  <p>{{ n }} °C</p>
  <p>{{ n }} s/min</p>
  <p>{{ n }} kg/m2</p>
  <p>{{ n }} mL/min</p>
  <p>{{ n }} g/L</p>
  <p>HR {{ n }}</p>
  <p>Mi {{ n }}</p>
  <p>ML {{ n }}</p>
</template>
<script setup>
const n = 1
</script>
`
	fs, err := ScanFile("units2.vue", ".vue", src)
	if err != nil {
		t.Fatal(err)
	}
	byLine := map[int][]string{}
	for _, f := range fs {
		if f.Kind == scan.KindJSXText {
			byLine[f.Line] = append(byLine[f.Line], f.Text)
		}
	}
	for line := 2; line <= 20; line++ {
		if len(byLine[line]) != 0 {
			t.Errorf("line %d health/fitness unit must be filtered, got %v", line, byLine[line])
		}
	}
	for line, want := range map[int]string{21: "HR", 22: "Mi", 23: "ML"} {
		if got := byLine[line]; len(got) != 1 || got[0] != want {
			t.Errorf("line %d texts = %v, want [%s]", line, got, want)
		}
	}
}
