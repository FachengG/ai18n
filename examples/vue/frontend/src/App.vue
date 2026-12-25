<!-- Example Vue provider: provideI18n must run in a parent component and
     useI18n in descendant components (see Content.vue). -->
<script setup lang="ts">
import { createI18n, provideI18n } from "./i18n/messages";
import Content from "./Content.vue";
import enUS from "../../backend/i18n/locales/en-US.json";
import frFR from "../../backend/i18n/locales/fr-FR.json";
import itIT from "../../backend/i18n/locales/it-IT.json";
import jaJP from "../../backend/i18n/locales/ja-JP.json";
import koKR from "../../backend/i18n/locales/ko-KR.json";
import zhCN from "../../backend/i18n/locales/zh-CN.json";

const props = defineProps<{ locale: string }>();
const catalogs = {
  "en-US": enUS,
  "fr-FR": frFR,
  "it-IT": itIT,
  "ja-JP": jaJP,
  "ko-KR": koKR,
  "zh-CN": zhCN,
};
provideI18n(createI18n(props.locale, catalogs, "en-US"));
</script>

<template>
  <Content />
</template>
