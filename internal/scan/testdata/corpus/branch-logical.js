// Logical &&/|| language branches (positive cases).
const lang = navigator.language
const name = 'Alex'
const both = (lang === 'zh' && 'Logical and copy') || 'English fallback' // want: js_language_branch, js_language_branch
const andOnly = lang === 'zh' && 'Logical and only copy' // want: js_language_branch
const andTemplate = lang === 'zh' && `逻辑 ${name} 文案` // want: js_language_branch
function returnAnd() { return lang === 'zh' && 'Return and copy' } // want: js_language_branch
const arrowAnd = lang => lang === 'zh' && 'Arrow copy' // want: js_language_branch
const parenArrow = (lang) => lang === 'zh' && 'Paren arrow copy' // want: js_language_branch
const semi = lang === 'zh' && 'Copy with semi; inside' || 'Fallback after semi' // want: js_language_branch, js_language_branch
