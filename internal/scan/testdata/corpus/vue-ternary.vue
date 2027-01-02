<script setup lang="ts">
const lang = navigator.language
const typedCheck = (['zh', 'en'] as const).some((x: string) => x === lang) ? '中文 typed vue' : 'English typed vue' // want: js_language_ternary, js_language_ternary
const scriptTernary = lang === 'zh' ? '中文脚本' : 'English script' // want: js_language_ternary, js_language_ternary
</script>

<template>
  <h1>{{ lang === 'zh' ? '中文模板' : 'English template' }}</h1> <!-- want: js_language_ternary, js_language_ternary -->
  <button :title="lang === 'zh' ? '中文提示' : 'English tip'">x</button> <!-- want: js_language_ternary, js_language_ternary -->
  <p>{{ lang === 'zh' ? t('k') : 'Only English branch' }}</p> <!-- want: js_language_ternary -->
  <p>{{ isReady ? 'Non lang template copy' : 'Other template copy' }}</p>
</template>
