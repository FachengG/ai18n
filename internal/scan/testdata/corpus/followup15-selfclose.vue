<template>
  <p>{{ lang === 'zh' ? '中文正常' : 'English normal' }}</p> <!-- want: js_language_ternary, js_language_ternary -->
</template>
<script src="./i18n.js" />
<script setup>
const lang = navigator.language
const msg = lang === 'zh' ? '中文脚本' : 'English script' // want: js_language_ternary, js_language_ternary
</script>
