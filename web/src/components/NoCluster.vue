<template>
  <GlassContainer class="no-cluster">
    <h2>{{ t("cluster.title") }}</h2>
    <p>{{ message || t("cluster.noCluster") }}</p>
  </GlassContainer>
</template>

<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { t } from "@/i18n";
defineProps({
  message: { type: String, default: "" },
});
</script>
