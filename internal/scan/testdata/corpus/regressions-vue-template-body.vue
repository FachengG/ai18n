<template>
  <p>abc {{ '</template>' }}</p>
</template>
<script setup>
const lang = navigator.language
const x = lang === 'zh' ? '中文脚本' : 'English script' // want: js_language_ternary, js_language_ternary
</script>
