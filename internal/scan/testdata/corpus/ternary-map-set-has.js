// Map/Set .has(lang) language checks (positive) and non-locale receivers (negative).
const lang = navigator.language
const map = new Map([['zh', 'zh'], ['en', 'en']])
const set = new Set(['zh', 'en'])
const mapHas = map.has(lang) ? 'Map has copy' : t('k') // want: js_language_ternary
const setHas = set.has(lang) ? 'Set has copy' : t('k') // want: js_language_ternary
const inlineMapHas = new Map([['zh', 'zh'], ['en', 'en']]).has(String(lang)) ? 'Inline map has copy' : t('k') // want: js_language_ternary
const optionalReceiver = map?.has(lang) ? 'Optional map has copy' : t('k') // want: js_language_ternary
const optionalCall = map.has?.(lang) ? 'Optional call map has copy' : t('k') // want: js_language_ternary
const negated = !set.has(lang) ? 'Negated set has copy' : t('k') // want: js_language_ternary
const inlineSetHas = new Set(['zh', 'en']).has((lang || 'en').toLowerCase()) ? 'Inline set has copy' : t('k') // want: js_language_ternary
const lowerSetHas = set.has(lang.toLowerCase()) ? 'Lower set has copy' : t('k') // want: js_language_ternary
const otherMap = new Map([['a', 'A'], ['b', 'B']])
const negMap = otherMap.has(lang) ? 'Non locale map copy' : t('k')
const allowed = new Set(['read', 'write'])
const negSet = allowed.has(lang) ? 'Non locale set copy' : t('k')
