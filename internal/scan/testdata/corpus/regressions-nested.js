const lang = navigator.language
const cond = getCond()
const isReady = check()
const status = (isReady ? true : false) ? 'Ready status' : 'Pending status'
const btn = (isReady ? true : false) && 'Submit button'
const x = (isReady ? true : false) || 'Fallback label'
const paren = lang === 'en' ? ('Hello paren') : 'Hola paren' // want: js_language_ternary
function f1() { if (lang === 'en') if (cond) return 'Nested yes text'; else return 'Nested no text' } // want: js_language_branch, js_language_branch
function f2() {
  if (lang === 'en') {
    if (cond) return 'Nested block text'; // want: js_language_branch
    for (const x of list) { msg = 'Loop branch text'; } // want: js_language_branch
  }
}
const nestedTernary = lang === 'en' ? (cond ? 'A text' : 'B text') : 'C text' // want: js_language_ternary, js_language_ternary, js_language_ternary
function f3() {
  if (lang === 'en') {
    const lang = 'zh';
    msg = lang === 'en' ? 'Inner shadow text' : 'Inner other text'; // want: js_language_ternary, js_language_ternary
  }
}
