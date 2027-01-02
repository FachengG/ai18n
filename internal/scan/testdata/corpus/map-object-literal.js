// Inline and variable-held locale object maps (positive cases).
const lang = navigator.language
const inline = ({ zh: '中文文案', en: 'English copy' })[lang] // want: js_language_map, js_language_map
const regionKeys = ({ 'zh-CN': '中文地区文案', 'en-US': 'English region copy' })[lang] // want: js_language_map, js_language_map
const withFallback = ({ zh: '中文A', en: 'EnglishA', default: 'FallbackA' })[lang] // want: js_language_map, js_language_map, js_language_map
const nested = ({ zh: { title: '嵌套中文', body: '嵌套正文' }, en: { title: 'Nested', body: 'Body' } })[lang] // want: js_language_map, js_language_map, js_language_map, js_language_map
const plain = { zh: '中文对象', en: 'English object' }[lang] // want: js_language_map, js_language_map
const variable = { zh: '中文变量', en: 'English variable' }; const picked = variable[lang] // want: js_language_map, js_language_map
const optional = ({ zh: '中文可选', en: 'English optional' })?.[lang] // want: js_language_map, js_language_map
