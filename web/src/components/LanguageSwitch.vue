<template>
  <GlassButton
    class="language-switch"
    :label="currentLocale === 'zh-CN' ? 'EN' : 'ZH'"
    :aria-label="switchLabel"
    :title="switchLabel"
    @click="toggleLocale"
  />
</template>

<script setup>
import { computed } from "vue";
import GlassButton from "./GlassButton.vue";
import { currentLocale, t, toggleLocale } from "@/i18n";

const switchLabel = computed(() =>
  currentLocale.value === "zh-CN"
    ? t("language.switchToEnglish")
    : t("language.switchToChinese"),
);
</script>
