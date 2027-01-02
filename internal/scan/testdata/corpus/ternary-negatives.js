// Non-language and suppressed ternary lookalikes (all negative).
const lang = navigator.language
const label = isReady ? 'Visible non-lang copy' : t('k')
const actionLabel = action === 'save' ? 'Saved work' : t('k')
const callArg = foo(lang) === 'en' ? 'Call arg not language' : t('k')
const slang = slang === 'en' ? 'slang contains lang' : t('k')
const commentOnly = 0 // lang === 'zh' ? 'Commented out copy' : t('k')
const stringOnly = "lang === 'zh' ? 'Inside string copy' : t('k')"
const classes = lang === 'zh' ? 'btn-primary' : 'btn-secondary'
const css = lang === 'zh' ? 'font-weight: 600' : 'font-weight: 700'
const utility = lang === 'zh' ? 'bg-red' : 'text-red-500'
const localeCode = lang === 'zh' ? 'zh-CN' : 'en-US'
