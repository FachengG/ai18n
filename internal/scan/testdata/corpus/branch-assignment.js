// Language-condition assignment branches (positive) and non-language conditions (negative).
const lang = navigator.language
let declared = ''
let result = ''
const item = { text: '' }
const nested = { text: '' }
if (lang === 'zh') declared = '中文 declared assignment'; else declared = 'English declared assignment' // want: js_language_branch, js_language_branch
if (lang === 'en') declared = 'English single if assignment' // want: js_language_branch
if (lang === 'zh') { result = '中文 assignment' } else { result = 'English assignment' } // want: js_language_branch, js_language_branch
if (lang === 'zh') item.text = '中文 unbraced member'; else item.text = 'English unbraced member' // want: js_language_branch, js_language_branch
if (lang === 'zh') { nested.text = '中文 nested member' } else { nested.text = 'English nested member' } // want: js_language_branch, js_language_branch
function switchAssign() { switch (lang) { case 'zh': result = '中文 switch assign'; case 'en': result = 'English switch assign' } } // want: js_language_branch, js_language_branch
const isReady = getReady()
if (isReady) { result = 'Non lang assignment' }
const action = getAction()
if (action === 'zh') result = 'Non locale action assignment'
