const lang = navigator.language
function makeDec(v: string) { return v }
class C { static { const label = lang === 'zh' ? '中文静态' : 'English static' } } // want: js_language_ternary, js_language_ternary
@dec(lang === 'zh' ? '中文装饰' : 'English dec') // want: js_language_ternary, js_language_ternary
class D { @propDec(lang === 'zh' ? '中文属性' : 'English prop') x = 1; constructor(@paramDec(lang === 'zh' ? '中文参数' : 'English param') p: string) {} } // want: js_language_ternary, js_language_ternary, js_language_ternary, js_language_ternary
