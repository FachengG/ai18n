package catalog

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	scantext "github.com/FachengG/ai18n/internal/scan/text"
)

// Add adds a canonical message in the primary language (or returns the existing
// one), auto-generates its tag, primary locale entry, empty scaffolds for every
// additional locale, and the Go variable, applies any provided additional
// language translations, and regenerates all configured codegen targets.
// translations maps any BCP-47 locale tag to its translation of source.
func (m *Manager) Add(source string, translations map[string]string) (MessageInfo, error) {
	return m.AddMessage(MessageInput{Source: source, Translations: translations})
}

func normalizeMessageInput(in MessageInput) MessageInput {
	in.Key = strings.TrimSpace(in.Key)
	in.StringsKey = strings.TrimSpace(in.StringsKey)
	in.Usage = strings.ToLower(strings.TrimSpace(in.Usage))
	in.Context = strings.TrimSpace(in.Context)
	in.Description = strings.TrimSpace(in.Description)
	in.Namespace = strings.TrimSpace(in.Namespace)
	in.Scope = strings.ToLower(strings.TrimSpace(in.Scope))
	in.Tag = normalizeTagSelector(in.Tag)
	return in
}

func sortedStringSet(set map[string]bool) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for value := range set {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func describeMessageChoice(msg ManifestMessage) string {
	parts := []string{"tag=" + msg.Tag}
	if msg.Key != "" {
		parts = append(parts, "key="+msg.Key)
	}
	if msg.StringsKey != "" {
		parts = append(parts, "strings_key="+msg.StringsKey)
	}
	if msg.Usage != "" {
		parts = append(parts, "usage="+msg.Usage)
	}
	if msg.Context != "" {
		parts = append(parts, "context="+strconv.Quote(msg.Context))
	}
	return strings.Join(parts, " ")
}

// AddOptions controls AddMessageWithOptions and AddBatch.
type AddOptions struct {
	DryRun     bool
	NoGenerate bool
	// AllowLegacyKey bypasses strict semantic-key validation for this batch
	// (migration/backfill escape hatch; existing legacy keys remain readable
	// regardless).
	AllowLegacyKey bool
}

// TranslationConflict reports one locale where duplicate-source messages in a
// migration batch carry differing translations.
type TranslationConflict struct {
	Locale string   `json:"locale"`
	Values []string `json:"values"`
	Tags   []string `json:"tags"`
}

// SourceCollision groups migrated messages that share canonical source text.
type SourceCollision struct {
	Source string `json:"source"`
	Count  int    `json:"count"`
	// Tags is sorted; Keys, Contexts, Namespaces, and Scopes are parallel
	// arrays aligned with Tags (empty string when that message has no value).
	Tags       []string              `json:"tags"`
	Keys       []string              `json:"keys,omitempty"`
	Contexts   []string              `json:"contexts,omitempty"`
	Namespaces []string              `json:"namespaces,omitempty"`
	Scopes     []string              `json:"scopes,omitempty"`
	Conflicts  []TranslationConflict `json:"conflicts,omitempty"`
}

// MessageMapping maps a semantic key to its generated tag and variable name.
type MessageMapping struct {
	Key      string `json:"key"`
	Tag      string `json:"tag"`
	Variable string `json:"variable"`
	Source   string `json:"source"`
	Existed  bool   `json:"existed"`
}

// AddBatchReport summarizes an AddBatch / AddMessageWithOptions run.
type AddBatchReport struct {
	DryRun           bool              `json:"dry_run"`
	Total            int               `json:"total"`
	Added            int               `json:"added"`
	Existing         int               `json:"existing"`
	Translations     int               `json:"translations"`
	SourceCollisions []SourceCollision `json:"source_collisions,omitempty"`
	Mappings         []MessageMapping  `json:"mappings,omitempty"`
	Items            []MessageInfo     `json:"items"`
}

// AddMessage adds or reuses one catalog message with default options.
func (m *Manager) AddMessage(in MessageInput) (MessageInfo, error) {
	return m.AddMessageWithOptions(in, AddOptions{})
}

// AddMessageWithOptions adds or reuses one catalog message. DryRun previews
// the allocated tag/variable and metadata without writing files; NoGenerate
// skips regenerating configured codegen targets (Go output is still refreshed).
func (m *Manager) AddMessageWithOptions(in MessageInput, opts AddOptions) (MessageInfo, error) {
	report, err := m.AddBatch([]MessageInput{in}, opts)
	if err != nil {
		return MessageInfo{}, err
	}
	return report.Items[0], nil
}

// AddBatch adds or reuses many catalog messages atomically and efficiently:
// the manifest and locale files are read once, validated in memory, written
// once, and configured codegen targets are regenerated once. On any error no
// files are changed. Source text is preserved byte-for-byte (including
// leading/trailing whitespace); only whitespace-only sources are rejected.
func (m *Manager) AddBatch(inputs []MessageInput, opts AddOptions) (AddBatchReport, error) {
	report := AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: make([]MessageInfo, 0, len(inputs))}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return report, err
	}
	sourceLocale := doc.SourceLocale
	if m.SourceLocale != "" {
		sourceLocale = m.SourceLocale
	}
	if sourceLocale == "" {
		return report, fmt.Errorf("no primary locale configured (initialize the catalog with \"ain init --source-locale <locale>\")")
	}
	doc.SourceLocale = sourceLocale
	keysAssigned := assignMissingKeys(&doc, m.KeyMaxLength)
	if err := validateManifest(doc); err != nil {
		return report, fmt.Errorf("invalid existing manifest: %w", err)
	}
	usedKeys := make(map[string]string, len(doc.Messages))
	for _, msg := range doc.Messages {
		if msg.Key != "" {
			usedKeys[msg.Key] = messageIdentity(msg)
		}
	}
	codec, err := NewTagCodec(doc.Seed)
	if err != nil {
		return report, err
	}
	maxSlot := int64(0)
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
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return report, err
	}
	providedByTag := map[string]map[string]string{}
	manifestChanged := keysAssigned

	fail := func(index int, err error) (AddBatchReport, error) {
		if len(inputs) > 1 {
			context := ""
			if index >= 0 && index < len(inputs) {
				key := strings.TrimSpace(inputs[index].Key)
				if key == "" && index < len(report.Items) {
					key = report.Items[index].Key
				}
				source := strings.TrimSpace(strings.ReplaceAll(inputs[index].Source, "\n", " "))
				runes := []rune(source)
				if len(runes) > 48 {
					source = string(runes[:48]) + "…"
				}
				parts := make([]string, 0, 2)
				if key != "" {
					parts = append(parts, fmt.Sprintf("key %q", key))
				}
				if source != "" {
					parts = append(parts, fmt.Sprintf("source %q", source))
				}
				if len(parts) > 0 {
					context = " (" + strings.Join(parts, ", ") + ")"
				}
			}
			if context != "" {
				return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, fmt.Errorf("item %d: %w%s", index+1, err, context)
			}
			return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, fmt.Errorf("item %d: %w", index+1, err)
		}
		return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, err
	}
	for index, rawInput := range inputs {
		in := normalizeMessageInput(rawInput)
		requestedKey := in.Key
		tagTargetIdx := -1
		if in.Tag != "" {
			var target *ManifestMessage
			for i := range doc.Messages {
				if doc.Messages[i].Tag == in.Tag {
					target = &doc.Messages[i]
					tagTargetIdx = i
					break
				}
			}
			if target == nil {
				return fail(index, fmt.Errorf("unknown message tag %s", in.Tag))
			}
			if in.Source == "" {
				in.Source = target.Source
			}
			if in.Key == "" {
				in.Key = target.Key
			}
			if in.Context == "" && in.Key == "" {
				in.Context = target.Context
			}
		}
		if err := validateSource(sourceLocale, in.Source); err != nil {
			return fail(index, err)
		}
		meta := ManifestMessage{Source: in.Source, Key: in.Key, StringsKey: in.StringsKey, Usage: in.Usage, Context: in.Context, Description: in.Description, Namespace: in.Namespace, Scope: in.Scope}
		if err := validateMessageMetadata(meta); err != nil {
			return fail(index, err)
		}
		provided := map[string]string{}
		for locale, text := range in.Translations {
			if !validLocaleTag(locale) {
				return fail(index, fmt.Errorf("invalid locale tag %q", locale))
			}
			if locale == sourceLocale {
				return fail(index, fmt.Errorf("cannot add a translation for the primary locale %s", locale))
			}
			if reason := validateTranslation(sourceLocale, locale, in.Source, text, m.placeholderOrder()); reason != "" {
				detail := fmt.Sprintf("source %q", in.Source)
				if in.Key != "" {
					detail = fmt.Sprintf("key %q, %s", in.Key, detail)
				}
				return fail(index, fmt.Errorf("invalid %s translation: %s (%s)", locale, reason, detail))
			}
			provided[locale] = text
		}

		matchIdx := -1
		if tagTargetIdx >= 0 {
			// A tag/unid-targeted batch item updates that exact message; an
			// explicit key field renames its semantic key while preserving the
			// tag, slot, translations, and source.
			matchIdx = tagTargetIdx
		} else if in.Key != "" {
			for i := range doc.Messages {
				if doc.Messages[i].Key != in.Key {
					continue
				}
				if doc.Messages[i].Source != in.Source {
					return fail(index, fmt.Errorf("message key %q is already used by source %q; choose a new --key or update the existing message", in.Key, doc.Messages[i].Source))
				}
				matchIdx = i
				break
			}
		} else {
			// Match an existing message with the same source+context even when
			// it already has a key (including auto-derived backfilled keys), so
			// repeated bare adds stay idempotent.
			var exact []int
			for i := range doc.Messages {
				msg := &doc.Messages[i]
				if msg.Source == in.Source && msg.Context == in.Context {
					exact = append(exact, i)
				}
			}
			if len(exact) == 1 {
				matchIdx = exact[0]
			} else if len(exact) > 1 {
				return fail(index, fmt.Errorf("source %q with context %q matches multiple messages; pass --key to select one", in.Source, in.Context))
			}
			if matchIdx == -1 {
				var candidates []string
				for _, msg := range doc.Messages {
					if msg.Source == in.Source {
						candidates = append(candidates, describeMessageChoice(msg))
					}
				}
				if len(candidates) > 0 && in.Context == "" {
					return fail(index, fmt.Errorf("source %q already exists with a different context or key (%s); pass --context or --key to distinguish this message", in.Source, strings.Join(candidates, "; ")))
				}
			}
		}

		existed := matchIdx >= 0
		var msg ManifestMessage
		if existed {
			msg = doc.Messages[matchIdx]
			tagUpdate := in.Tag != ""
			if !tagUpdate && in.Context != "" && msg.Context != in.Context {
				return fail(index, fmt.Errorf("message %s already has context %q; (key, source, context) is immutable for idempotent add (use a new key/context or an explicit tag-targeted batch update)", msg.Tag, msg.Context))
			}
			if !tagUpdate {
				for locale, text := range provided {
					if existing := locales[locale][msg.Tag]; existing != "" && existing != text {
						return fail(index, fmt.Errorf("translation for locale %s tag %s already exists (%q); use ain set or a batch item with tag/unid to update it", locale, msg.Tag, existing))
					}
				}
			}
			changed := false
			if tagUpdate && in.Key != "" && msg.Key != in.Key {
				if m.StrictKeys && !opts.AllowLegacyKey {
					if err := validateStrictNewSemanticKey(in.Key); err != nil {
						return fail(index, err)
					}
				}
				for i := range doc.Messages {
					if i != matchIdx && doc.Messages[i].Key == in.Key {
						return fail(index, fmt.Errorf("message key %q is already used by tag %s; choose a unique key", in.Key, doc.Messages[i].Tag))
					}
				}
				oldKey := msg.Key
				msg.Key = in.Key
				msg.IdentifierSlug = ""
				ensureAutoIdentifierSlug(&msg, m.KeyMaxLength)
				identity := messageIdentity(msg)
				if oldKey != "" && usedKeys[oldKey] == identity {
					delete(usedKeys, oldKey)
				}
				usedKeys[msg.Key] = identity
				changed = true
			}
			if in.Context != "" && msg.Context != in.Context {
				msg.Context = in.Context
				changed = true
			}
			if in.StringsKey != "" && msg.StringsKey != in.StringsKey {
				msg.StringsKey = in.StringsKey
				changed = true
			}
			if in.Usage != "" && msg.Usage != in.Usage {
				msg.Usage = in.Usage
				changed = true
			}
			if in.Description != "" && msg.Description != in.Description {
				msg.Description = in.Description
				changed = true
			}
			if in.Namespace != "" && msg.Namespace != in.Namespace {
				msg.Namespace = in.Namespace
				changed = true
			}
			if in.Scope != "" && msg.Scope != in.Scope {
				msg.Scope = in.Scope
				changed = true
			}
			if changed {
				doc.Messages[matchIdx] = msg
				manifestChanged = true
			}
			report.Existing++
		} else {
			if m.StrictKeys && !opts.AllowLegacyKey && requestedKey != "" {
				if err := validateStrictNewSemanticKey(requestedKey); err != nil {
					return fail(index, err)
				}
			}
			if maxSlot >= codec.TotalSlots() {
				return fail(index, fmt.Errorf("tag space exhausted"))
			}
			maxSlot++
			tag := codec.TagForSlot(maxSlot)
			if tag == "" {
				return fail(index, fmt.Errorf("tag space exhausted"))
			}
			if in.Key == "" {
				identity := messageIdentity(ManifestMessage{Source: in.Source, Context: in.Context})
				in.Key = deriveMissingKey(ManifestMessage{Source: in.Source, Context: in.Context}, identity, usedKeys, m.KeyMaxLength)
				usedKeys[in.Key] = identity
			}
			msg = ManifestMessage{
				Tag: tag, Source: in.Source, Key: in.Key, StringsKey: in.StringsKey, Usage: in.Usage, Context: in.Context,
				Description: in.Description, Namespace: in.Namespace, Scope: in.Scope,
				Locations: []string{},
			}
			ensureAutoIdentifierSlug(&msg, m.KeyMaxLength)
			doc.Messages = append(doc.Messages, msg)
			manifestChanged = true
			report.Added++
		}
		if len(provided) > 0 {
			if providedByTag[msg.Tag] == nil {
				providedByTag[msg.Tag] = map[string]string{}
			}
			for locale, text := range provided {
				providedByTag[msg.Tag][locale] = text
				report.Translations++
			}
		}
		report.Items = append(report.Items, MessageInfo{
			Tag: msg.Tag, Source: msg.Source, Key: msg.Key, StringsKey: msg.StringsKey, Usage: msg.Usage, Context: msg.Context,
			Description: msg.Description, Namespace: msg.Namespace, Scope: msg.Scope,
			VarName: messageVarNameForMessage(doc, msg, m.KeyMaxLength), Existed: existed,
		})
	}
	if err := validateManifest(doc); err != nil {
		return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, err
	}
	// Build machine-readable key -> tag/variable mappings and a duplicate-source
	// collision report (including translation conflicts) for migration workflows.
	mappingSeen := map[string]bool{}
	for i, info := range report.Items {
		key := info.Key
		if key == "" && i < len(inputs) {
			key = strings.TrimSpace(inputs[i].Key)
		}
		if key == "" || mappingSeen[info.Tag] {
			continue
		}
		mappingSeen[info.Tag] = true
		report.Mappings = append(report.Mappings, MessageMapping{
			Key: key, Tag: info.Tag, Variable: info.VarName, Source: info.Source, Existed: info.Existed,
		})
	}
	type collisionTagInfo struct {
		key, context, namespace, scope string
	}
	type collisionAccum struct {
		tagInfo   map[string]collisionTagInfo
		valueTags map[string]map[string]map[string]bool
	}
	// Report duplicate-source groups that involve at least one message from
	// this batch, including existing messages in the catalog (for example a
	// frontend migration colliding with backend messages). This makes
	// cross-catalog source collisions and differing translations visible.
	batchSources := map[string]bool{}
	for _, info := range report.Items {
		batchSources[info.Source] = true
	}
	groupBySource := map[string]*collisionAccum{}
	var sourceOrder []string
	for _, msg := range doc.Messages {
		if !batchSources[msg.Source] {
			continue
		}
		acc := groupBySource[msg.Source]
		if acc == nil {
			acc = &collisionAccum{
				tagInfo:   map[string]collisionTagInfo{},
				valueTags: map[string]map[string]map[string]bool{},
			}
			groupBySource[msg.Source] = acc
			sourceOrder = append(sourceOrder, msg.Source)
		}
		if _, seen := acc.tagInfo[msg.Tag]; seen {
			continue
		}
		acc.tagInfo[msg.Tag] = collisionTagInfo{
			key: msg.Key, context: msg.Context, namespace: msg.Namespace, scope: msg.Scope,
		}
		localeSet := map[string]bool{sourceLocale: true}
		for locale := range locales {
			localeSet[locale] = true
		}
		for locale := range providedByTag[msg.Tag] {
			localeSet[locale] = true
		}
		for locale := range localeSet {
			text := ""
			if values := locales[locale]; values != nil {
				text = values[msg.Tag]
			}
			if locale == sourceLocale {
				// Source locale canonical value is the message source; new tags
				// may not be present in the pre-write locales map yet.
				text = msg.Source
			}
			if provided := providedByTag[msg.Tag]; provided != nil {
				if v, ok := provided[locale]; ok {
					text = v
				}
			}
			if text == "" {
				continue
			}
			if acc.valueTags[locale] == nil {
				acc.valueTags[locale] = map[string]map[string]bool{}
			}
			if acc.valueTags[locale][text] == nil {
				acc.valueTags[locale][text] = map[string]bool{}
			}
			acc.valueTags[locale][text][msg.Tag] = true
		}
	}
	sort.Strings(sourceOrder)
	for _, source := range sourceOrder {
		acc := groupBySource[source]
		if len(acc.tagInfo) < 2 {
			continue
		}
		tags := make([]string, 0, len(acc.tagInfo))
		for tag := range acc.tagInfo {
			tags = append(tags, tag)
		}
		sort.Strings(tags)
		group := SourceCollision{Source: source, Count: len(tags), Tags: tags}
		for _, tag := range tags {
			info := acc.tagInfo[tag]
			group.Keys = append(group.Keys, info.key)
			group.Contexts = append(group.Contexts, info.context)
			group.Namespaces = append(group.Namespaces, info.namespace)
			group.Scopes = append(group.Scopes, info.scope)
		}
		localesList := make([]string, 0, len(acc.valueTags))
		for locale := range acc.valueTags {
			localesList = append(localesList, locale)
		}
		sort.Strings(localesList)
		for _, locale := range localesList {
			values := acc.valueTags[locale]
			if len(values) < 2 {
				continue
			}
			conflict := TranslationConflict{Locale: locale}
			valList := make([]string, 0, len(values))
			for value := range values {
				valList = append(valList, value)
			}
			sort.Strings(valList)
			conflict.Values = valList
			allTags := map[string]bool{}
			for _, tags := range values {
				for tag := range tags {
					allTags[tag] = true
				}
			}
			conflict.Tags = sortedStringSet(allTags)
			group.Conflicts = append(group.Conflicts, conflict)
		}
		report.SourceCollisions = append(report.SourceCollisions, group)
	}
	if opts.DryRun {
		return report, nil
	}
	pendingLocales := map[string]bool{}
	for _, translations := range providedByTag {
		for locale := range translations {
			if _, ok := locales[locale]; !ok {
				pendingLocales[locale] = true
			}
		}
	}
	if _, ok := locales[sourceLocale]; !ok {
		pendingLocales[sourceLocale] = true
	}
	if err := m.preflightGeneratedOutputs(doc, !opts.NoGenerate, pendingLocales); err != nil {
		return AddBatchReport{DryRun: opts.DryRun, Total: len(inputs), Items: []MessageInfo{}}, err
	}
	if manifestChanged {
		if err := writeManifest(m.manifestPath(), doc); err != nil {
			return AddBatchReport{}, err
		}
	}
	// Ensure every locale needed by translations exists, scaffold every current
	// tag, apply primary sources and provided translations, then write once.
	for _, translations := range providedByTag {
		for locale := range translations {
			if _, ok := locales[locale]; !ok {
				locales[locale] = map[string]string{}
			}
		}
	}
	if _, ok := locales[sourceLocale]; !ok {
		locales[sourceLocale] = map[string]string{}
	}
	localeNames := make([]string, 0, len(locales))
	for locale := range locales {
		localeNames = append(localeNames, locale)
	}
	sort.Strings(localeNames)
	for _, locale := range localeNames {
		messages := locales[locale]
		for _, msg := range doc.Messages {
			if _, ok := messages[msg.Tag]; !ok {
				if locale == sourceLocale {
					messages[msg.Tag] = msg.Source
				} else {
					messages[msg.Tag] = ""
				}
			}
			if locale == sourceLocale {
				messages[msg.Tag] = msg.Source
			}
		}
		for tag, translations := range providedByTag {
			if text, ok := translations[locale]; ok {
				messages[tag] = text
			}
		}
		if err := m.writeLocale(locale, messages); err != nil {
			return AddBatchReport{}, err
		}
	}
	if err := m.syncGeneratedGo(doc); err != nil {
		return AddBatchReport{}, err
	}
	if !opts.NoGenerate {
		if _, err := m.generateTargets(); err != nil {
			return AddBatchReport{}, err
		}
	}
	return report, nil
}

// SetTranslation applies a translation by canonical source text (no manual tag/hash).
func (m *Manager) SetTranslation(locale, source, text string) error {
	return m.SetTranslationFor(locale, MessageSelector{Source: source}, text)
}

// SetTranslationForKey applies a translation by stable semantic key.
func (m *Manager) SetTranslationForKey(locale, key, text string) error {
	return m.SetTranslationFor(locale, MessageSelector{Key: key}, text)
}

// SetTranslationFor applies a translation selected by selector. Key selects a
// message by semantic key; otherwise Source (optionally narrowed by Context)
// selects it. Ambiguous sources return an error listing the candidate
// key/context values so callers can pick one explicitly.
func (m *Manager) SetTranslationFor(locale string, sel MessageSelector, text string) error {
	sel.Key = strings.TrimSpace(sel.Key)
	sel.Context = strings.TrimSpace(sel.Context)
	sel.Tag = normalizeTagSelector(sel.Tag)
	hasSelector := sel.Tag != "" || sel.Key != "" || strings.TrimSpace(sel.Source) != ""
	if strings.TrimSpace(locale) == "" || strings.TrimSpace(text) == "" || !hasSelector {
		if sel.Key != "" {
			return fmt.Errorf("locale, key and text are required")
		}
		if sel.Tag != "" {
			return fmt.Errorf("locale, tag and text are required")
		}
		return fmt.Errorf("locale, source and text are required")
	}
	doc, err := loadManifest(m.manifestPath())
	if err != nil {
		return err
	}
	if err := validateManifest(doc); err != nil {
		return fmt.Errorf("invalid manifest: %w", err)
	}
	var matches []*ManifestMessage
	if sel.Tag != "" {
		for i := range doc.Messages {
			if doc.Messages[i].Tag == sel.Tag {
				matches = append(matches, &doc.Messages[i])
				break
			}
		}
		if len(matches) == 0 {
			return fmt.Errorf("message tag %q not found", sel.Tag)
		}
	} else if sel.Key != "" {
		for i := range doc.Messages {
			msg := &doc.Messages[i]
			if msg.Key != sel.Key {
				continue
			}
			if strings.TrimSpace(sel.Source) != "" && msg.Source != sel.Source {
				return fmt.Errorf("message key %q has source %q, not %q", sel.Key, msg.Source, sel.Source)
			}
			matches = append(matches, msg)
		}
		if len(matches) == 0 {
			return fmt.Errorf("message key %q not found", sel.Key)
		}
	} else {
		for i := range doc.Messages {
			msg := &doc.Messages[i]
			if msg.Source != sel.Source {
				continue
			}
			if sel.Context != "" && msg.Context != sel.Context {
				continue
			}
			matches = append(matches, msg)
		}
		if len(matches) == 0 {
			return fmt.Errorf("source message not found: %q (add it first with: ain add %s)", sel.Source, scantext.ShellQuote(sel.Source))
		}
		if len(matches) > 1 {
			choices := make([]string, 0, len(matches))
			for _, msg := range matches {
				choices = append(choices, describeMessageChoice(*msg))
			}
			return fmt.Errorf("source %q is ambiguous across multiple messages (%s); pass --key or --context to select one", sel.Source, strings.Join(choices, "; "))
		}
	}
	msg := matches[0]
	locales, err := loadLocales(m.localesDir())
	if err != nil {
		return err
	}
	translations, ok := locales[locale]
	if !ok {
		return fmt.Errorf("locale %s does not exist (create it with \"ain new-locale <locale>\")", locale)
	}
	if reason := validateTranslation(doc.SourceLocale, locale, msg.Source, text, m.placeholderOrder()); reason != "" {
		return fmt.Errorf("invalid translation for %s: %s", locale, reason)
	}
	translations[msg.Tag] = text
	if err := m.writeLocale(locale, translations); err != nil {
		return err
	}
	// Refresh the Go output (its hover comments include every locale's
	// translation) and configured codegen targets so generated freshness stays
	// valid after a set edit.
	if err := m.syncGeneratedGo(doc); err != nil {
		return err
	}
	_, err = m.generateTargets()
	return err
}
