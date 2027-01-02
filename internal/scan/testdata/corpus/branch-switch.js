// Language-condition switch return branches (positive cases).
const lang = navigator.language
const name = 'Alex'
function switchBasic() { switch (lang) { case 'zh': return '中文 switch 文案'; case 'en': return 'English switch copy' } } // want: js_language_branch, js_language_branch
function switchDefault() { switch (lang) { case 'zh': return '中文 switch return'; case 'en': return 'English switch return'; default: return 'Other switch return' } } // want: js_language_branch, js_language_branch, js_language_branch
function switchLower() { switch (lang.toLowerCase()) { case 'zh': case 'zh-cn': return '中文 lower switch'; case 'en': return 'English lower switch' } } // want: js_language_branch, js_language_branch
function switchBlock() { switch (lang) { case 'zh': { return '中文 block case' } case 'en': { return 'English block case' } } } // want: js_language_branch, js_language_branch
function switchParam(l) { switch (l) { case 'zh': return '中文 switch param'; case 'en': return 'English switch param' } } // want: js_language_branch, js_language_branch
function switchTemplate() { switch (lang) { case 'zh': return `中文 ${name}`; case 'en': return `English ${name}` } } // want: js_language_branch, js_language_branch
function switchFallback() { switch (lang || 'en') { case 'zh': return 'Switch fallback subject' } } // want: js_language_branch
