const lang = navigator.language
const ready = true
const a = lang === 'zh' ? (ready ? '中文就绪' : '中文等待') : 'English ready' // want: js_language_ternary, js_language_ternary, js_language_ternary
const b = lang === 'zh' ? ready ? '中文就绪2' : '中文等待2' : 'English ready2' // want: js_language_ternary, js_language_ternary, js_language_ternary
function branch() { if (lang === 'zh') return ready ? '中文分支就绪' : '中文分支等待'; return 'English branch ready' } // want: js_language_branch, js_language_branch, js_language_branch
