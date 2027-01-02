const lang = navigator.language
const cond = getCond()
function a() { if (lang === 'zh') return { zh: '中文返回', en: 'English return' } } // want: js_language_map, js_language_map
function b() { let labels; if (lang === 'zh') { labels = { zh: '中文分支', en: 'English branch' } } } // want: js_language_map, js_language_map
function c() { if (lang === 'en') { const x = { title: 'Local const title text' } } } // want: js_language_branch
function d() { if (lang === 'en') { const x = cond ? 'Local C' : 'Local D'; y = cond ? 'Assign E' : 'Assign F' } }
function e() { if (lang === 'en') return cond ? 'Return G' : 'Return H' } // want: js_language_branch, js_language_branch
