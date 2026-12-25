<!-- Child component consuming the context provided by App.vue. -->
<script setup lang="ts">
import {
  useI18n,
  m_EN_repay_shareholder_loan__DrFj,
  m_EN_welcome_name__JF34,
} from "./i18n/messages";

const { t } = useI18n();
</script>

<template>
  <main>
    <h1>{{ t(m_EN_repay_shareholder_loan__DrFj) }}</h1>
    <p>{{ t(m_EN_welcome_name__JF34, { name: "Ada" }) }}</p>
  </main>
</template>
