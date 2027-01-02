package catalog

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SourceLocaleRejection describes one message that prevents promoting a locale
// to the canonical source locale.
type SourceLocaleRejection struct {
	Tag    string `json:"tag"`
	Key    string `json:"key,omitempty"`
	Source string `json:"source"`
	Reason string `json:"reason"`
}

// SourceLocaleMapping records one message's generated variable name change
// caused by promoting a new source locale (variable prefixes encode the
// primary locale code, and source-derived slugs may change).
type SourceLocaleMapping struct {
	Tag         string `json:"tag"`
	Key         string `json:"key,omitempty"`
	Source      string `json:"source"`
	OldVariable string `json:"old_variable"`
	NewVariable string `json:"new_variable"`
}

// SetSourceLocaleOptions configures SetSourceLocaleWithOptions.
type SetSourceLocaleOptions struct {
	DryRun     bool
	MappingOut string // optional path (relative to root) for old->new variable mappings
}

// SetSourceLocaleReport summarizes SetSourceLocale.
type SetSourceLocaleReport struct {
	From              string                  `json:"from"`
	To                string                  `json:"to"`
	Messages          int                     `json:"messages"`
	DryRun            bool                    `json:"dry_run"`
	Changed           bool                    `json:"changed"`
	OldVariablePrefix string                  `json:"old_variable_prefix,omitempty"`
	NewVariablePrefix string                  `json:"new_variable_prefix,omitempty"`
	RenamedVariables  int                     `json:"renamed_variables,omitempty"`
	MappingOut        string                  `json:"mapping_out,omitempty"`
	Rejected          []SourceLocaleRejection `json:"rejected,omitempty"`
}

// SetSourceLocale promotes an existing locale's translations to the canonical
// source messages and demotes the previous source locale to a translation.
// Tags, slots, semantic keys, scopes, contexts, descriptions and non-primary
// translations are preserved. Validation runs up front and reports every
// rejected message (CJK in en* sources, empty translations or placeholder
// mismatches) before any file is written.
func (m *Manager) SetSourceLocale(locale string, dryRun bool) (SetSourceLocaleReport, error) {
	return m.SetSourceLocaleWithOptions(locale, SetSourceLocaleOptions{DryRun: dryRun})
}

// SetSourceLocaleWithOptions promotes a locale like SetSourceLocale and
// optionally writes old->new variable mappings for updating source references.
func (m *Manager) SetSourceLocaleWithOptions(locale string, opts SetSourceLocaleOptions) (SetSourceLocaleReport, error) {
	dryRun := opts.DryRun
	locale = strings.TrimSpace(locale)
	if locale == "" {
		return SetSourceLocaleReport{}, fmt.Errorf("target source locale is required")
	}
	if !validLocaleTag(locale) {
		return SetSourceLocaleReport{}, fmt.Errorf("invalid locale tag %q", locale)
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return SetSourceLocaleReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return SetSourceLocaleReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	report := SetSourceLocaleReport{
		From: doc.SourceLocale, To: locale, Messages: len(doc.Messages), DryRun: dryRun,
		OldVariablePrefix: doc.LocaleIdentifierCode(doc.SourceLocale),
	}
	oldDoc := doc
	oldDoc.Messages = append([]ManifestMessage(nil), doc.Messages...)
	if locale == doc.SourceLocale {
		return report, fmt.Errorf("locale %s is already the canonical source locale", locale)
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return SetSourceLocaleReport{}, err
	}
	promoted, ok := locales[locale]
	if !ok {
		return report, fmt.Errorf("locale %s does not exist (create it with \"ain new-locale %s\")", locale, locale)
	}
	oldSourceLocale := doc.SourceLocale
	oldSources := make([]string, len(doc.Messages))
	newSources := make([]string, len(doc.Messages))
	var rejected []SourceLocaleRejection
	reject := func(msg ManifestMessage, source, reason string) {
		rejected = append(rejected, SourceLocaleRejection{Tag: msg.Tag, Key: msg.Key, Source: source, Reason: reason})
	}
	newSourceByTag := make(map[string]string, len(doc.Messages))
	for i, msg := range doc.Messages {
		oldSources[i] = msg.Source
		newSource, ok := promoted[msg.Tag]
		if !ok || strings.TrimSpace(newSource) == "" {
			reject(msg, msg.Source, fmt.Sprintf("missing translation in %s", locale))
			continue
		}
		if err := validateSource(locale, newSource); err != nil {
			reject(msg, newSource, err.Error())
			continue
		}
		newSourceByTag[msg.Tag] = newSource
	}
	if len(rejected) == 0 {
		for i, msg := range doc.Messages {
			newSource := newSourceByTag[msg.Tag]
			newSources[i] = newSource
			// Demoted old source becomes the translation for oldSourceLocale.
			if oldSource := oldSources[i]; oldSource != newSource {
				if reason := validateTranslation(locale, oldSourceLocale, newSource, oldSource, m.placeholderOrder()); reason != "" {
					reject(msg, oldSource, fmt.Sprintf("%s translation: %s", oldSourceLocale, reason))
					continue
				}
			}
			for _, other := range sortedLocaleMapNames(locales) {
				if other == locale || other == oldSourceLocale {
					continue
				}
				text := locales[other][msg.Tag]
				if strings.TrimSpace(text) == "" {
					continue
				}
				if reason := validateTranslation(locale, other, newSource, text, m.placeholderOrder()); reason != "" {
					reject(msg, newSource, fmt.Sprintf("%s translation: %s", other, reason))
				}
			}
		}
	}
	if len(rejected) > 0 {
		report.Rejected = rejected
		parts := make([]string, 0, len(rejected))
		for _, r := range rejected {
			label := r.Tag
			if r.Key != "" {
				label += " (" + r.Key + ")"
			}
			parts = append(parts, fmt.Sprintf("%s: %s", label, r.Reason))
		}
		const maxReported = 20
		detail := strings.Join(parts, "; ")
		if len(parts) > maxReported {
			detail = strings.Join(parts[:maxReported], "; ") + fmt.Sprintf("; … and %d more", len(parts)-maxReported)
		}
		return report, fmt.Errorf("cannot promote %s to source locale: %d message(s) rejected: %s", locale, len(rejected), detail)
	}
	doc.SourceLocale = locale
	for i := range doc.Messages {
		ensureAutoIdentifierSlug(&doc.Messages[i], m.KeyMaxLength)
		doc.Messages[i].Source = newSourceByTag[doc.Messages[i].Tag]
	}
	if err := validateManifest(doc); err != nil {
		return report, fmt.Errorf("cannot promote %s to source locale: %w", locale, err)
	}
	report.NewVariablePrefix = doc.LocaleIdentifierCode(locale)
	report.Changed = true
	var mappings []SourceLocaleMapping
	for i := range doc.Messages {
		oldMsg := oldDoc.Messages[i]
		newMsg := doc.Messages[i]
		oldVar := messageVarNameForMessage(oldDoc, oldMsg, m.KeyMaxLength)
		newVar := messageVarNameForMessage(doc, newMsg, m.KeyMaxLength)
		if oldVar != newVar {
			report.RenamedVariables++
			mappings = append(mappings, SourceLocaleMapping{
				Tag: newMsg.Tag, Key: newMsg.Key, Source: newMsg.Source,
				OldVariable: oldVar, NewVariable: newVar,
			})
		}
	}
	if dryRun {
		return report, nil
	}
	if err := m.preflightGeneratedOutputs(doc, true, nil); err != nil {
		return report, err
	}
	if m.SourceLocale != "" && m.SourceLocale == oldSourceLocale {
		m.SourceLocale = locale
	}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return report, err
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return report, err
	}
	if _, err := m.generateTargets(); err != nil {
		return report, err
	}
	if mappingPath := strings.TrimSpace(opts.MappingOut); mappingPath != "" {
		outPath := m.resolve(mappingPath)
		payload := struct {
			SchemaVersion     int                   `json:"schema_version"`
			From              string                `json:"from"`
			To                string                `json:"to"`
			OldVariablePrefix string                `json:"old_variable_prefix"`
			NewVariablePrefix string                `json:"new_variable_prefix"`
			Mappings          []SourceLocaleMapping `json:"mappings"`
		}{
			SchemaVersion: 1, From: oldDoc.SourceLocale, To: locale,
			OldVariablePrefix: report.OldVariablePrefix, NewVariablePrefix: report.NewVariablePrefix,
			Mappings: mappings,
		}
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return report, err
		}
		raw = append(raw, '\n')
		if err := writeStringFile(outPath, string(raw)); err != nil {
			return report, err
		}
		report.MappingOut = outPath
	}
	return report, nil
}

func sortedLocaleMapNames(locales map[string]map[string]string) []string {
	names := make([]string, 0, len(locales))
	for name := range locales {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// RemoveMapping records one message whose stable tag changed after removal
// compacted the sequential slot order.
type RemoveMapping struct {
	OldTag      string `json:"old_tag"`
	NewTag      string `json:"new_tag"`
	Key         string `json:"key,omitempty"`
	Source      string `json:"source"`
	OldVariable string `json:"old_variable"`
	NewVariable string `json:"new_variable"`
}

// RemoveOptions configures RemoveMessageWithOptions.
type RemoveOptions struct {
	DryRun    bool
	KeepSlots bool // tombstone the removed slot instead of compacting/retagging later messages
}

// RemoveReport summarizes RemoveMessage and PruneUnusedMessages.
type RemoveReport struct {
	DryRun              bool            `json:"dry_run"`
	RemovedTag          string          `json:"removed_tag,omitempty"`
	RemovedKey          string          `json:"removed_key,omitempty"`
	RemovedSource       string          `json:"removed_source,omitempty"`
	Remaining           int             `json:"remaining"`
	Retagged            int             `json:"retagged"`
	KeepSlots           bool            `json:"keep_slots,omitempty"`
	TombstonedSlots     []int64         `json:"tombstoned_slots,omitempty"`
	RemovedTranslations int             `json:"removed_translations"`
	RemovedTags         []string        `json:"removed_tags,omitempty"`
	RemovedKeys         []string        `json:"removed_keys,omitempty"`
	Mappings            []RemoveMapping `json:"mappings,omitempty"`
}

// RemoveMessage removes one message selected by exact tag/UNID or semantic key
// and compacts the sequential slot order (later messages receive new tags;
// RemoveReport contains the complete old_tag -> new_tag mapping).
func (m *Manager) RemoveMessage(selector string, dryRun bool) (RemoveReport, error) {
	return m.RemoveMessageWithOptions(selector, RemoveOptions{DryRun: dryRun})
}

// RemoveMessageWithOptions removes one message. With KeepSlots the removed
// slot is tombstoned in manifest removed_slots and no remaining message is
// retagged; without KeepSlots later slots are compacted and the report maps
// every changed tag/variable.
func (m *Manager) RemoveMessageWithOptions(selector string, opts RemoveOptions) (RemoveReport, error) {
	selector = strings.TrimSpace(selector)
	if selector == "" {
		return RemoveReport{}, fmt.Errorf("message tag or key is required")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return RemoveReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return RemoveReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	index := -1
	normalized := normalizeTagSelector(selector)
	for i, msg := range doc.Messages {
		if msg.Tag == normalized {
			index = i
			break
		}
	}
	if index < 0 {
		for i, msg := range doc.Messages {
			if msg.Key == selector {
				index = i
				break
			}
		}
	}
	if index < 0 {
		return RemoveReport{}, fmt.Errorf("message tag or key %q not found", selector)
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return RemoveReport{}, err
	}
	oldDoc := doc
	removed := doc.Messages[index]
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return RemoveReport{}, err
	}
	report := RemoveReport{
		DryRun:        opts.DryRun,
		RemovedTag:    removed.Tag,
		RemovedKey:    removed.Key,
		RemovedSource: removed.Source,
		KeepSlots:     opts.KeepSlots,
	}
	if opts.KeepSlots {
		slot, ok := codec.SlotForTag(removed.Tag)
		if !ok {
			return RemoveReport{}, fmt.Errorf("message tag %q is invalid for seed %s", removed.Tag, doc.Seed)
		}
		remaining := make([]ManifestMessage, 0, len(doc.Messages)-1)
		for i, msg := range doc.Messages {
			if i != index {
				remaining = append(remaining, msg)
			}
		}
		doc.Messages = remaining
		doc.RemovedSlots = append(append([]int64(nil), doc.RemovedSlots...), slot)
		sort.Slice(doc.RemovedSlots, func(i, j int) bool { return doc.RemovedSlots[i] < doc.RemovedSlots[j] })
		if err := validateManifest(doc); err != nil {
			return RemoveReport{}, fmt.Errorf("manifest would be invalid after removing %s: %w", removed.Tag, err)
		}
		report.Remaining = len(doc.Messages)
		report.TombstonedSlots = []int64{slot}
		newLocales := make(map[string]map[string]string, len(locales))
		for _, locale := range sortedLocaleMapNames(locales) {
			values := locales[locale]
			if _, ok := values[removed.Tag]; ok {
				report.RemovedTranslations++
			}
			next := make(map[string]string, len(doc.Messages))
			for _, msg := range doc.Messages {
				if value, ok := values[msg.Tag]; ok {
					next[msg.Tag] = value
				} else if locale == doc.SourceLocale {
					next[msg.Tag] = msg.Source
				}
			}
			newLocales[locale] = next
		}
		if opts.DryRun {
			return report, nil
		}
		if err := m.preflightGeneratedOutputs(doc, true, nil); err != nil {
			return report, err
		}
		if err := writeManifest(m.manifestPath(), doc); err != nil {
			return report, err
		}
		for _, locale := range sortedLocaleMapNames(newLocales) {
			if err := m.writeLocale(locale, newLocales[locale]); err != nil {
				return report, err
			}
		}
		if err := m.syncGeneratedGo(doc); err != nil {
			return report, err
		}
		if _, err := m.generateTargets(); err != nil {
			return report, err
		}
		return report, nil
	}
	oldVariables := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		oldVariables[msg.Tag] = messageVarNameForMessage(oldDoc, msg, m.KeyMaxLength)
	}
	remaining := make([]ManifestMessage, 0, len(doc.Messages)-1)
	oldTags := make([]string, 0, len(doc.Messages)-1)
	for i, msg := range doc.Messages {
		if i == index {
			continue
		}
		remaining = append(remaining, msg)
		oldTags = append(oldTags, msg.Tag)
	}
	for i := range remaining {
		newTag := codec.TagForSlot(int64(i + 1))
		if newTag == "" {
			return RemoveReport{}, fmt.Errorf("failed to derive tag for slot %d", i+1)
		}
		remaining[i].Tag = newTag
	}
	doc.Messages = remaining
	doc.RemovedSlots = nil
	if err := validateManifest(doc); err != nil {
		return RemoveReport{}, fmt.Errorf("manifest would be invalid after removing %s: %w", removed.Tag, err)
	}
	report.Remaining = len(doc.Messages)
	newVariables := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		newVariables[msg.Tag] = messageVarNameForMessage(doc, msg, m.KeyMaxLength)
	}
	for i, msg := range doc.Messages {
		oldTag := oldTags[i]
		if oldTag == msg.Tag {
			continue
		}
		report.Retagged++
		report.Mappings = append(report.Mappings, RemoveMapping{
			OldTag: oldTag, NewTag: msg.Tag, Key: msg.Key, Source: msg.Source,
			OldVariable: oldVariables[oldTag], NewVariable: newVariables[msg.Tag],
		})
	}
	newLocales := make(map[string]map[string]string, len(locales))
	for _, locale := range sortedLocaleMapNames(locales) {
		values := locales[locale]
		if _, ok := values[removed.Tag]; ok {
			report.RemovedTranslations++
		}
		next := make(map[string]string, len(remaining))
		for i, msg := range doc.Messages {
			oldTag := oldTags[i]
			if value, ok := values[oldTag]; ok {
				next[msg.Tag] = value
			} else if locale == doc.SourceLocale {
				next[msg.Tag] = msg.Source
			}
		}
		newLocales[locale] = next
	}
	if opts.DryRun {
		return report, nil
	}
	if err := m.preflightGeneratedOutputs(doc, true, nil); err != nil {
		return report, err
	}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return report, err
	}
	for _, locale := range sortedLocaleMapNames(newLocales) {
		if err := m.writeLocale(locale, newLocales[locale]); err != nil {
			return report, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return report, err
	}
	if _, err := m.generateTargets(); err != nil {
		return report, err
	}
	return report, nil
}

// PruneUnusedMessages removes every message currently reported as unused by
// Check (unused_tags), including tombstoning slots with keepSlots=true so no
// remaining message is retagged. With keepSlots=false the remaining messages
// are compacted once into sequential slots.
func (m *Manager) PruneUnusedMessages(dryRun, keepSlots bool) (RemoveReport, error) {
	check, err := m.Check()
	if err != nil {
		return RemoveReport{}, err
	}
	var blocking []string
	for _, violation := range check.Violations {
		// The unused_threshold gate is the very condition pruning resolves and
		// does not affect unused-message detection reliability.
		if strings.HasPrefix(violation, "unused message count ") && strings.Contains(violation, "unused_threshold") {
			continue
		}
		blocking = append(blocking, violation)
	}
	if len(blocking) > 0 {
		first := blocking[0]
		if len(blocking) > 1 {
			first += fmt.Sprintf(" (and %d more)", len(blocking)-1)
		}
		return RemoveReport{}, fmt.Errorf("refusing to prune: ain check reports %d violation(s) that make unused-message detection unreliable (%s); fix check violations first (run ain check --json)", len(blocking), first)
	}
	report := RemoveReport{DryRun: dryRun, KeepSlots: keepSlots}
	unused := map[string]bool{}
	for _, tag := range check.UnusedTags {
		unused[tag] = true
	}
	if len(unused) == 0 {
		doc, err := loadManifest(m.manifestPath())
		if err != nil {
			return RemoveReport{}, err
		}
		report.Remaining = len(doc.Messages)
		return report, nil
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return RemoveReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return RemoveReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	oldDoc := doc
	oldDoc.Messages = append([]ManifestMessage(nil), doc.Messages...)
	oldVariables := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		oldVariables[msg.Tag] = messageVarNameForMessage(oldDoc, msg, m.KeyMaxLength)
	}
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return RemoveReport{}, err
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return RemoveReport{}, err
	}
	removedTags := map[string]bool{}
	remaining := make([]ManifestMessage, 0, len(doc.Messages))
	oldTags := make([]string, 0, len(doc.Messages))
	var removedSlots []int64
	removedKeyByTag := map[string]string{}
	for _, msg := range doc.Messages {
		if unused[msg.Tag] {
			removedTags[msg.Tag] = true
			removedKeyByTag[msg.Tag] = msg.Key
			if keepSlots {
				if slot, ok := codec.SlotForTag(msg.Tag); ok {
					removedSlots = append(removedSlots, slot)
				}
			}
			continue
		}
		remaining = append(remaining, msg)
		oldTags = append(oldTags, msg.Tag)
	}
	if len(removedTags) == 0 {
		report.Remaining = len(doc.Messages)
		return report, nil
	}
	if !keepSlots {
		for i := range remaining {
			newTag := codec.TagForSlot(int64(i + 1))
			if newTag == "" {
				return RemoveReport{}, fmt.Errorf("failed to derive tag for slot %d", i+1)
			}
			if newTag != oldTags[i] {
				report.Retagged++
			}
			remaining[i].Tag = newTag
		}
		doc.RemovedSlots = nil
	} else {
		sort.Slice(removedSlots, func(i, j int) bool { return removedSlots[i] < removedSlots[j] })
		doc.RemovedSlots = append(append([]int64(nil), doc.RemovedSlots...), removedSlots...)
		sort.Slice(doc.RemovedSlots, func(i, j int) bool { return doc.RemovedSlots[i] < doc.RemovedSlots[j] })
		report.TombstonedSlots = removedSlots
	}
	doc.Messages = remaining
	if err := validateManifest(doc); err != nil {
		return RemoveReport{}, fmt.Errorf("manifest would be invalid after pruning: %w", err)
	}
	report.RemovedTag = ""
	report.RemovedKey = ""
	report.Remaining = len(doc.Messages)
	report.RemovedTags = sortedStringSet(removedTags)
	for _, tag := range report.RemovedTags {
		if key := removedKeyByTag[tag]; key != "" {
			report.RemovedKeys = append(report.RemovedKeys, key)
		} else {
			report.RemovedKeys = append(report.RemovedKeys, "")
		}
	}
	if !keepSlots {
		for i, msg := range doc.Messages {
			oldTag := oldTags[i]
			if oldTag == msg.Tag {
				continue
			}
			report.Mappings = append(report.Mappings, RemoveMapping{
				OldTag: oldTag, NewTag: msg.Tag, Key: msg.Key, Source: msg.Source,
				OldVariable: oldVariables[oldTag], NewVariable: messageVarNameForMessage(doc, msg, m.KeyMaxLength),
			})
		}
	}
	newLocales := make(map[string]map[string]string, len(locales))
	for _, locale := range sortedLocaleMapNames(locales) {
		values := locales[locale]
		for tag := range removedTags {
			if _, ok := values[tag]; ok {
				report.RemovedTranslations++
			}
		}
		next := make(map[string]string, len(doc.Messages))
		for i, msg := range doc.Messages {
			oldTag := oldTags[i]
			if value, ok := values[oldTag]; ok {
				next[msg.Tag] = value
			} else if locale == doc.SourceLocale {
				next[msg.Tag] = msg.Source
			}
		}
		newLocales[locale] = next
	}
	if dryRun {
		return report, nil
	}
	if err := m.preflightGeneratedOutputs(doc, true, nil); err != nil {
		return report, err
	}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return report, err
	}
	for _, locale := range sortedLocaleMapNames(newLocales) {
		if err := m.writeLocale(locale, newLocales[locale]); err != nil {
			return report, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return report, err
	}
	if _, err := m.generateTargets(); err != nil {
		return report, err
	}
	return report, nil
}

// EditSourceReport summarizes EditMessage/EditSource.
type EditSourceReport struct {
	Tag               string `json:"tag"`
	Key               string `json:"key,omitempty"`
	OldSource         string `json:"old_source"`
	NewSource         string `json:"new_source"`
	OldStringsKey     string `json:"old_strings_key,omitempty"`
	NewStringsKey     string `json:"new_strings_key,omitempty"`
	StringsKeyChanged bool   `json:"strings_key_changed,omitempty"`
	OldUsage          string `json:"old_usage,omitempty"`
	NewUsage          string `json:"new_usage,omitempty"`
	UsageChanged      bool   `json:"usage_changed,omitempty"`
	OldVariable       string `json:"old_variable"`
	NewVariable       string `json:"new_variable"`
	VariableChanged   bool   `json:"variable_changed"`
	TranslationsCheck int    `json:"translations_checked"`
	DryRun            bool   `json:"dry_run"`
	Changed           bool   `json:"changed"`
}

// EditMessageOptions selects metadata updates for EditMessage. A nil pointer
// leaves that field unchanged; a non-nil pointer replaces it.
type EditMessageOptions struct {
	Source     *string
	StringsKey *string
	Usage      *string // "" clears usage; "resource" marks a resource-only message
	DryRun     bool
}

// EditMessage updates one message's canonical source text and/or apple_strings
// key override while preserving its tag, slot, semantic key, metadata and
// translations. Source changes are validated up front (CJK rules plus
// placeholder/format verb compatibility with every existing non-empty
// translation); strings_key must be unique across the manifest. The generated
// variable name normally stays stable because the semantic key is preserved;
// manifests without a key (or with a stale source-derived key) can change it.
func (m *Manager) EditMessage(sel MessageSelector, opts EditMessageOptions) (EditSourceReport, error) {
	sel.Tag = normalizeTagSelector(sel.Tag)
	sel.Key = strings.TrimSpace(sel.Key)
	if sel.Tag == "" && sel.Key == "" {
		return EditSourceReport{}, fmt.Errorf("select the message with --tag or --key")
	}
	if opts.Source == nil && opts.StringsKey == nil && opts.Usage == nil {
		return EditSourceReport{}, fmt.Errorf("provide --source, --strings-key and/or --usage to update")
	}
	if opts.Source != nil && strings.TrimSpace(*opts.Source) == "" {
		return EditSourceReport{}, fmt.Errorf("new source message must not be empty")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return EditSourceReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return EditSourceReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	index := -1
	if sel.Tag != "" {
		for i, msg := range doc.Messages {
			if msg.Tag == sel.Tag {
				index = i
				break
			}
		}
		if index < 0 {
			return EditSourceReport{}, fmt.Errorf("message tag %q not found", sel.Tag)
		}
	} else {
		for i, msg := range doc.Messages {
			if msg.Key == sel.Key {
				index = i
				break
			}
		}
		if index < 0 {
			return EditSourceReport{}, fmt.Errorf("message key %q not found", sel.Key)
		}
	}
	oldDoc := doc
	oldDoc.Messages = append([]ManifestMessage(nil), doc.Messages...)
	msg := doc.Messages[index]
	ensureAutoIdentifierSlug(&doc.Messages[index], m.KeyMaxLength)
	msg = doc.Messages[index]
	report := EditSourceReport{
		Tag: msg.Tag, Key: msg.Key, OldSource: msg.Source, NewSource: msg.Source,
		OldStringsKey: msg.StringsKey, NewStringsKey: msg.StringsKey,
		OldUsage: msg.Usage, NewUsage: msg.Usage,
		OldVariable: messageVarNameForMessage(oldDoc, msg, m.KeyMaxLength), DryRun: opts.DryRun,
	}
	sourceChanged := false
	if opts.Source != nil && *opts.Source != msg.Source {
		if err := validateSource(doc.SourceLocale, *opts.Source); err != nil {
			return report, err
		}
		doc.Messages[index].Source = *opts.Source
		sourceChanged = true
	}
	stringsKeyChanged := false
	if opts.StringsKey != nil {
		next := strings.TrimSpace(*opts.StringsKey)
		if next == "" {
			return report, fmt.Errorf("strings_key must not be empty when provided")
		}
		if next != msg.StringsKey {
			doc.Messages[index].StringsKey = next
			stringsKeyChanged = true
		}
	}
	usageChanged := false
	if opts.Usage != nil {
		next := strings.ToLower(strings.TrimSpace(*opts.Usage))
		if next != "" && next != "resource" {
			return report, fmt.Errorf("invalid message usage %q (expected resource or empty)", *opts.Usage)
		}
		if next != msg.Usage {
			doc.Messages[index].Usage = next
			usageChanged = true
		}
	}
	if msg.StringsKey != doc.Messages[index].StringsKey {
		report.NewStringsKey = doc.Messages[index].StringsKey
		report.StringsKeyChanged = true
	}
	if msg.Usage != doc.Messages[index].Usage {
		report.UsageChanged = true
	}
	report.NewSource = doc.Messages[index].Source
	report.NewStringsKey = doc.Messages[index].StringsKey
	report.NewUsage = doc.Messages[index].Usage
	if !sourceChanged && !stringsKeyChanged && !usageChanged {
		report.NewSource = msg.Source
		report.NewStringsKey = msg.StringsKey
		report.NewUsage = msg.Usage
		report.NewVariable = report.OldVariable
		return report, nil
	}
	if err := validateManifest(doc); err != nil {
		return report, fmt.Errorf("message update rejected: %w", err)
	}
	report.NewVariable = messageVarNameForMessage(doc, doc.Messages[index], m.KeyMaxLength)
	report.VariableChanged = report.NewVariable != report.OldVariable
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return report, err
	}
	if sourceChanged {
		newSource := doc.Messages[index].Source
		var problems []string
		for _, locale := range sortedLocaleMapNames(locales) {
			if locale == doc.SourceLocale {
				continue
			}
			text := locales[locale][msg.Tag]
			if strings.TrimSpace(text) == "" {
				continue
			}
			report.TranslationsCheck++
			if reason := validateTranslation(doc.SourceLocale, locale, newSource, text, m.placeholderOrder()); reason != "" {
				problems = append(problems, fmt.Sprintf("%s tag %s: %s", locale, msg.Tag, reason))
			}
		}
		if len(problems) > 0 {
			const maxReported = 20
			detail := strings.Join(problems, "; ")
			if len(problems) > maxReported {
				detail = strings.Join(problems[:maxReported], "; ") + fmt.Sprintf("; … and %d more", len(problems)-maxReported)
			}
			return report, fmt.Errorf("source update for %s would invalidate %d translation(s): %s", msg.Tag, len(problems), detail)
		}
	}
	report.Changed = true
	if opts.DryRun {
		return report, nil
	}
	if err := m.preflightGeneratedOutputs(doc, true, nil); err != nil {
		return report, err
	}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return report, err
	}
	if sourceChanged {
		if messages, ok := locales[doc.SourceLocale]; ok {
			messages[msg.Tag] = doc.Messages[index].Source
		}
	}
	if stringsKeyChanged || usageChanged {
		// Metadata comments live in every locale file; refresh all locales from
		// the just-written manifest so strings_key/usage edits stay in sync.
		for _, locale := range sortedLocaleMapNames(locales) {
			if err := m.writeLocale(locale, locales[locale]); err != nil {
				return report, err
			}
		}
	} else if sourceChanged {
		if messages, ok := locales[doc.SourceLocale]; ok {
			if err := m.writeLocale(doc.SourceLocale, messages); err != nil {
				return report, err
			}
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return report, err
	}
	if _, err := m.generateTargets(); err != nil {
		return report, err
	}
	return report, nil
}

// EditSource updates one message's canonical source text while preserving its
// tag, slot, semantic key, metadata and translations.
func (m *Manager) EditSource(sel MessageSelector, newSource string, dryRun bool) (EditSourceReport, error) {
	return m.EditMessage(sel, EditMessageOptions{Source: &newSource, DryRun: dryRun})
}

// MergeTagChange records how one source-catalog message mapped into the target
// catalog during MergeCatalog.
type MergeTagChange struct {
	OldTag  string `json:"old_tag"`
	NewTag  string `json:"new_tag"`
	Key     string `json:"key,omitempty"`
	Source  string `json:"source"`
	Context string `json:"context,omitempty"`
	Action  string `json:"action"` // reused, added, or remapped
}

// MergeOptions configures MergeCatalog.
type MergeOptions struct {
	DryRun     bool
	NoGenerate bool
}

// MergeReport summarizes MergeCatalog.
type MergeReport struct {
	Source       string            `json:"source"`
	DryRun       bool              `json:"dry_run"`
	Added        int               `json:"added"`
	Reused       int               `json:"reused"`
	Remapped     int               `json:"remapped"`
	Translations int               `json:"translations"`
	TagMap       map[string]string `json:"tag_map"`
	Changes      []MergeTagChange  `json:"changes,omitempty"`
}

// MergeCatalog imports another catalog with the same seed and source locale,
// preserving tags where possible. Existing target messages are reused by tag,
// semantic key, or source+context; new messages are appended in sequential slot
// order, so a source tag is preserved only when its slot is the next free slot.
// Translations are copied from the source catalog's sibling locales directory
// for locales that exist in the target (and fill empty target translations).
func (m *Manager) MergeCatalog(path string, opts MergeOptions) (MergeReport, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return MergeReport{}, fmt.Errorf("source manifest or catalog directory is required")
	}
	srcManifest := m.resolve(path)
	if info, err := os.Stat(srcManifest); err == nil && info.IsDir() {
		candidates := []string{
			filepath.Join(srcManifest, "manifest.json"),
			filepath.Join(srcManifest, "i18n", "manifest.json"),
			filepath.Join(srcManifest, "backend", "i18n", "manifest.json"),
		}
		found := ""
		for _, candidate := range candidates {
			if fileExists(candidate) {
				found = candidate
				break
			}
		}
		if found == "" {
			return MergeReport{}, fmt.Errorf("merge source directory %s does not contain manifest.json", path)
		}
		srcManifest = found
	}
	srcDoc, err := loadManifest(srcManifest)
	if err != nil {
		return MergeReport{}, fmt.Errorf("merge source: %w", err)
	}
	if err := validateManifest(srcDoc); err != nil {
		return MergeReport{}, fmt.Errorf("merge source manifest: %w", err)
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return MergeReport{}, err
	}
	if err := validateManifest(doc); err != nil {
		return MergeReport{}, fmt.Errorf("invalid manifest: %w", err)
	}
	if strings.TrimSpace(srcDoc.Seed) != strings.TrimSpace(doc.Seed) {
		return MergeReport{}, fmt.Errorf("merge requires the same catalog seed (target %q, source %q); use ain migrate or ain add --key for catalogs with different seeds", doc.Seed, srcDoc.Seed)
	}
	if srcDoc.SourceLocale != doc.SourceLocale {
		return MergeReport{}, fmt.Errorf("merge requires the same source locale (target %s, source %s)", doc.SourceLocale, srcDoc.SourceLocale)
	}
	srcLocales, err := loadLocales(filepath.Join(filepath.Dir(srcManifest), "locales"))
	if err != nil {
		return MergeReport{}, fmt.Errorf("merge source locales: %w", err)
	}
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return MergeReport{}, err
	}
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return MergeReport{}, err
	}
	report := MergeReport{Source: srcManifest, DryRun: opts.DryRun, TagMap: map[string]string{}}
	targetByTag := map[string]int{}
	targetByKey := map[string]int{}
	for i, msg := range doc.Messages {
		targetByTag[msg.Tag] = i
		if msg.Key != "" {
			targetByKey[msg.Key] = i
		}
	}
	var conflicts []string
	for _, srcMsg := range srcDoc.Messages {
		matched := -1
		if idx, ok := targetByKey[srcMsg.Key]; ok && srcMsg.Key != "" {
			existing := doc.Messages[idx]
			if existing.Source != srcMsg.Source {
				conflicts = append(conflicts, fmt.Sprintf("key %q maps to different source in target: %q vs source %q", srcMsg.Key, existing.Source, srcMsg.Source))
				continue
			}
			matched = idx
		} else if idx, ok := targetByTag[srcMsg.Tag]; ok {
			existing := doc.Messages[idx]
			if existing.Source == srcMsg.Source && (existing.Key == srcMsg.Key || existing.Key == "" || srcMsg.Key == "") {
				matched = idx
			}
		}
		if matched < 0 && srcMsg.Key == "" {
			// Keyless messages are identified by source+context. Keyed messages
			// are identified by key, so keyed duplicates of the same source are
			// valid distinct messages and must not be conflated here.
			var candidates []int
			for i, msg := range doc.Messages {
				if msg.Key == "" && msg.Source == srcMsg.Source && msg.Context == srcMsg.Context {
					candidates = append(candidates, i)
				}
			}
			if len(candidates) == 1 {
				matched = candidates[0]
			} else if len(candidates) > 1 {
				conflicts = append(conflicts, fmt.Sprintf("source %q with context %q matches multiple target messages", srcMsg.Source, srcMsg.Context))
				continue
			}
		}
		if matched >= 0 {
			targetTag := doc.Messages[matched].Tag
			report.Reused++
			report.TagMap[srcMsg.Tag] = targetTag
			action := "reused"
			if targetTag != srcMsg.Tag {
				action = "remapped"
				report.Remapped++
			}
			report.Changes = append(report.Changes, MergeTagChange{
				OldTag: srcMsg.Tag, NewTag: targetTag, Key: srcMsg.Key, Source: srcMsg.Source,
				Context: srcMsg.Context, Action: action,
			})
			// Fill empty/missing translations from the source catalog.
			for _, locale := range sortedLocaleMapNames(locales) {
				if locale == doc.SourceLocale {
					continue
				}
				text := srcLocales[locale][srcMsg.Tag]
				if strings.TrimSpace(text) == "" {
					continue
				}
				if strings.TrimSpace(locales[locale][targetTag]) != "" {
					continue
				}
				if reason := validateTranslation(doc.SourceLocale, locale, doc.Messages[matched].Source, text, m.placeholderOrder()); reason != "" {
					conflicts = append(conflicts, fmt.Sprintf("%s tag %s (%s): %s", locale, srcMsg.Tag, doc.Messages[matched].Source, reason))
					continue
				}
				locales[locale][targetTag] = text
				report.Translations++
			}
			continue
		}
		// Append as a new message with the next slot after messages and tombstones.
		maxSlot := int64(len(doc.Messages)) + int64(len(doc.RemovedSlots))
		for _, msg := range doc.Messages {
			if slot, ok := codec.SlotForTag(msg.Tag); ok && slot > maxSlot {
				maxSlot = slot
			}
		}
		for _, slot := range doc.RemovedSlots {
			if slot > maxSlot {
				maxSlot = slot
			}
		}
		if maxSlot >= codec.TotalSlots() {
			return report, fmt.Errorf("tag space exhausted")
		}
		newTag := codec.TagForSlot(maxSlot + 1)
		if newTag == "" {
			return report, fmt.Errorf("tag space exhausted")
		}
		msg := ManifestMessage{
			Tag: newTag, Source: srcMsg.Source, Key: srcMsg.Key, IdentifierSlug: srcMsg.IdentifierSlug,
			StringsKey: srcMsg.StringsKey, Usage: srcMsg.Usage, Context: srcMsg.Context,
			Description: srcMsg.Description, Namespace: srcMsg.Namespace, Scope: srcMsg.Scope,
			Locations: []string{},
		}
		ensureAutoIdentifierSlug(&msg, m.KeyMaxLength)
		// Validate translations copied for the new message.
		provided := map[string]string{}
		for _, locale := range sortedLocaleMapNames(locales) {
			if locale == doc.SourceLocale {
				continue
			}
			text := srcLocales[locale][srcMsg.Tag]
			if strings.TrimSpace(text) == "" {
				continue
			}
			if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, text, m.placeholderOrder()); reason != "" {
				conflicts = append(conflicts, fmt.Sprintf("%s tag %s (%s): %s", locale, srcMsg.Tag, msg.Source, reason))
				continue
			}
			provided[locale] = text
		}
		doc.Messages = append(doc.Messages, msg)
		targetByTag[newTag] = len(doc.Messages) - 1
		if msg.Key != "" {
			targetByKey[msg.Key] = len(doc.Messages) - 1
		}
		report.Added++
		report.TagMap[srcMsg.Tag] = newTag
		action := "added"
		if newTag != srcMsg.Tag {
			action = "remapped"
			report.Remapped++
		}
		report.Changes = append(report.Changes, MergeTagChange{
			OldTag: srcMsg.Tag, NewTag: newTag, Key: msg.Key, Source: msg.Source,
			Context: msg.Context, Action: action,
		})
		for locale, text := range provided {
			if locales[locale] == nil {
				locales[locale] = map[string]string{}
			}
			locales[locale][newTag] = text
			report.Translations++
		}
	}
	if len(conflicts) > 0 {
		const maxReported = 20
		detail := strings.Join(conflicts, "; ")
		if len(conflicts) > maxReported {
			detail = strings.Join(conflicts[:maxReported], "; ") + fmt.Sprintf("; … and %d more", len(conflicts)-maxReported)
		}
		return report, fmt.Errorf("merge rejected: %s", detail)
	}
	slugBackfilled := false
	for i := range doc.Messages {
		if ensureAutoIdentifierSlug(&doc.Messages[i], m.KeyMaxLength) {
			slugBackfilled = true
		}
	}
	if err := validateManifest(doc); err != nil {
		return report, fmt.Errorf("merged manifest invalid: %w", err)
	}
	if opts.DryRun || report.Added == 0 && report.Translations == 0 && !slugBackfilled {
		return report, nil
	}
	if err := m.preflightGeneratedOutputs(doc, !opts.NoGenerate, nil); err != nil {
		return report, err
	}
	if err := writeManifest(m.manifestPath(), doc); err != nil {
		return report, err
	}
	if _, ok := locales[doc.SourceLocale]; !ok {
		locales[doc.SourceLocale] = map[string]string{}
	}
	for _, locale := range sortedLocaleMapNames(locales) {
		values := locales[locale]
		for _, msg := range doc.Messages {
			if _, ok := values[msg.Tag]; !ok {
				if locale == doc.SourceLocale {
					values[msg.Tag] = msg.Source
				} else {
					values[msg.Tag] = ""
				}
			}
			if locale == doc.SourceLocale {
				values[msg.Tag] = msg.Source
			}
		}
		if err := m.writeLocale(locale, values); err != nil {
			return report, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return report, err
	}
	if !opts.NoGenerate {
		if _, err := m.generateTargets(); err != nil {
			return report, err
		}
	}
	return report, nil
}
