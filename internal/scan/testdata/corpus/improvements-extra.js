// Intentional AST extensions over the legacy heuristic scanner:
// nested arrays inside locale maps and toString/valueOf condition tails.
const lang = navigator.language
const nested = ({ zh: ['苹果', '香蕉'], en: ['Apple', 'Banana'] })[lang] // want: js_language_map, js_language_map, js_language_map, js_language_map
const strCond = (lang === 'zh').toString() ? '中文 text' : 'English text' // want: js_language_ternary, js_language_ternary
const bracket = obj['language'] === 'zh' ? '中文 bracket' : 'English bracket' // want: js_language_ternary, js_language_ternary
