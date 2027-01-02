const lang = navigator.language
const cond = getCond()
function a() { if (lang === 'zh') return { title: '中文返回对象' } } // want: js_language_branch
function b() { let labels; if (lang === 'zh') { labels = { title: '中文分支对象' } } } // want: js_language_branch
function c() { switch (lang) { case 'zh': return { title: '中文switchobj' }; case 'en': return { title: 'English switchobj' } } } // want: js_language_branch, js_language_branch
function d() { if (lang === 'zh') { const data = { key: 'Object value copy' } } }
function e() { if (lang === 'zh') return cond ? '中文A' : 'EnglishA' } // want: js_language_branch, js_language_branch
function f() { if (lang === 'zh') return '中文'; // want: js_language_branch
;
return 'English'; } // want: js_language_branch
