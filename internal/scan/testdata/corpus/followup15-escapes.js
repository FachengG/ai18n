const lang = navigator.language
const a = lang === 'zh' ? 'Caf\u00e9 break' : 'English unicode escape' // want: js_language_ternary, js_language_ternary
const b = lang === 'zh' ? 'It\'s here' : 'English quote' // want: js_language_ternary, js_language_ternary
