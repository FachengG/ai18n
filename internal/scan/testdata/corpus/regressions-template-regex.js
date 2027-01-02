const lang = navigator.language
const c = lang === 'en' ? `${/`/.test('x')} items` : t('k') // want: js_language_ternary
