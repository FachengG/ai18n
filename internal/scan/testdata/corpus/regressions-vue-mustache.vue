<template>
  <p>{{ lang === 'zh' ? '中文}}' : 'English' }}</p> <!-- want: js_language_ternary, js_language_ternary -->
  <p>{{ foo({a:{b:1}}) }}</p>
</template>
<script setup>
const lang = navigator.language
const y = lang === 'zh' ? '中文脚本2' : 'English script2' <!-- want: js_language_ternary, js_language_ternary -->
</script>
