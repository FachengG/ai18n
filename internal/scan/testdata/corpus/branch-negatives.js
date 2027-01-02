// Language-branch lookalikes and nested branch literals that must stay silent.
const lang = navigator.language
const isReady = getReady()
function switchRole(role) { switch (role) { case 'zh': return 'Non lang switch copy' } }
function switchAction(action) { switch (action) { case 'save': return 'Saved work' } }
function switchLocaleCode() { switch (lang) { case 'zh': return 'zh-CN' } }
function switchDebug() { switch (lang) { case 'zh': console.log('中文 debug log'); break } }
function ifAction(action) { if (action === 'zh') { return 'Non locale if copy' } }
function ifReady() { if (isReady) { return 'Non lang if copy' } }
const nonLangLogical = isReady && 'Non lang and copy'
function nestedCall() { if (lang === 'zh') { foo('Call arg copy') } }
function nestedArray() { if (lang === 'zh') { const list = ['Array element copy'] } }
function nestedObject() { if (lang === 'zh') { const data = { key: 'Object value copy' } } }
