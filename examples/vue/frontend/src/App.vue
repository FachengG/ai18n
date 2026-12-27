<!-- Root provider: loads runtime catalogs fetched by main.ts and provides a
     reactive i18n context to descendant views. -->
<script setup lang="ts">
import { createReactiveI18n, provideReactiveI18n, type LocaleCatalogs } from "./i18n/messages";
import Content from "./Content.vue";

const props = defineProps<{ catalogs: LocaleCatalogs }>();
provideReactiveI18n(createReactiveI18n("en-US", props.catalogs, "en-US"));
</script>

<template>
  <Content />
</template>
