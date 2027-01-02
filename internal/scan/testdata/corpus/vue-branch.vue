<script setup lang="ts">
const lang = navigator.language
const name = 'Alex'
function pick() { if (lang === 'zh') { return '中文 Vue 分支' } else { return 'English Vue branch' } } // want: js_language_branch, js_language_branch
const label = lang === 'zh' ? '中文标签' : 'English label' // want: js_language_ternary, js_language_ternary
function byLocale(locale: string) { if (locale === 'zh') return '中文 typed locale'; return 'English typed locale' } // want: js_language_branch, js_language_branch
const branchTemplate = lang === 'zh' && `逻辑 ${name} 文案` // want: js_language_branch
</script>

<template>
  <div :aria-label="lang === 'zh' ? '中文标签' : 'English label'">x</div> <!-- want: js_language_ternary, js_language_ternary -->
  <span>{{ lang === 'zh' ? '中文段落' : 'English paragraph' }}</span> <!-- want: js_language_ternary, js_language_ternary -->
</template>
