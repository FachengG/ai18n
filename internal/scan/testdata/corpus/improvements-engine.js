// Intentional improvements over the legacy heuristic scanner (recorded per G2/code review):
// 1) logical language conditions in ternaries are recognized;
// 2) boolean-guarded language conditions are recognized;
// 3) single-pair locale maps stay silent (negative).
const lang = navigator.language
const cond = getCond()
const a = lang === 'en' && cond ? 'LogA' : 'LogB' // want: js_language_ternary, js_language_ternary
const b = lang === 'en' || cond ? 'LogC' : 'LogD' // want: js_language_ternary, js_language_ternary
const c = (cond ? true : lang === 'zh') ? 'CondTern' : t('k') // want: js_language_ternary
const singlePair = Object.fromEntries([['zh', '中文FE2']])
