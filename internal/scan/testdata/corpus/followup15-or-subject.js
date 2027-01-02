const lang = navigator.language
const a = (window.foo || navigator.language) === 'zh' ? '中文 or subject' : 'English or subject' // want: js_language_ternary, js_language_ternary
const saved = window.savedPref
const active = saved || navigator.language
const b = active === 'zh' ? '中文 active or' : 'English active or' // want: js_language_ternary, js_language_ternary
const arr = ['zh', 'en']
const c = arr.includes(window.foo || lang) ? '中文 includes or' : 'English includes or' // want: js_language_ternary, js_language_ternary
const map = new Map([['zh', '中文 map or'], ['en', 'English map or']]) // want: js_language_map, js_language_map
const d = map.get(window.foo || lang)
