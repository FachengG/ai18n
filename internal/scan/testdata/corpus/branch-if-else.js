// Language-condition if/else returns (positive cases).
const lang = navigator.language
function ifElseBraced() { if (lang === 'zh') { return '中文 if 文案' } else { return 'English if copy' } } // want: js_language_branch, js_language_branch
function singleReturn() { if (lang === 'zh') return '中文 single if'; return 'English fallback line' } // want: js_language_branch, js_language_branch
function guardClause() { if (lang !== 'zh') return 'English guard fallback'; return '中文 guard copy' } // want: js_language_branch, js_language_branch
function braceFallback() { if (lang === 'zh') { return '中文 brace' } return 'English after brace newline' } // want: js_language_branch, js_language_branch
function elseIfChain() { if (lang.startsWith('zh')) { return '中文 else-if' } else if (lang.startsWith('en')) { return 'English else-if' } return 'Other return copy' } // want: js_language_branch, js_language_branch, js_language_branch
function byLocale(locale) { if (locale === 'zh') return '中文 locale copy'; return 'English locale fallback' } // want: js_language_branch, js_language_branch
function byParam(l) { if (l === 'zh') return '中文 param copy'; return 'English param fallback' } // want: js_language_branch, js_language_branch
function reversedIf() { if ('zh' === lang) { return '中文 reversed branch' } else { return 'English reversed branch' } } // want: js_language_branch, js_language_branch
