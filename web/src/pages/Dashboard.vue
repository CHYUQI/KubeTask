<template>
  <div class="dashboard">
    <PageHeading :title="t('dashboard.title')">
      <GlassButton
        :label="loading ? t('common.refreshing') : t('common.refresh')"
        :disabled="loading"
        @click="loadDashboard"
      />
    </PageHeading>
    <div class="stat-cards" :aria-busy="loading">
      <GlassContainer
        v-for="card in statCards"
        :key="card.key"
        :to="{ path: '/tasks', query: card.phase ? { phase: card.phase } : {} }"
        class="stat-card"
      >
        <span class="stat-label">{{ card.label }}</span
        ><span class="stat-value">{{
          loading
            ? "…"
            : loaded
              ? stats[card.key].toLocaleString(localeTag)
              : "—"
        }}</span>
      </GlassContainer>
    </div>
    <GlassContainer v-if="clusterError" class="no-cluster">
      <h2>{{ t("cluster.title") }}</h2>
      <p>{{ clusterError }}</p>
    </GlassContainer>
    <GlassContainer v-else-if="error" class="error-msg" role="alert">{{
      formatError(error)
    }}</GlassContainer>
    <DashboardCharts v-if="!clusterError && !error" :stats="stats" :trend="trendData" :loading="loading" :loaded="loaded" />
  </div>
</template>
<script setup>
import { computed, ref, onMounted, onUnmounted } from "vue";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import GlassContainer from "@/components/GlassContainer.vue";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import DashboardCharts from "@/components/DashboardCharts.vue";
import { errorState, formatError, localeTag, t } from "@/i18n";
const { clusterError, handleApiError } = useClusterStatus();
const loading = ref(true), loaded = ref(false), error = ref(null);
const stats = ref({ total: 0, running: 0, succeeded: 0, failed: 0, pending: 0, suspended: 0, onetime: 0, cron: 0, delay: 0 });
const trendData = ref([]);
const statCards = computed(() => [
  { key: "total", label: t("dashboard.allTasks") },
  {
    key: "running",
    label: t("dashboard.running"),
    phase: "Running",
  },
  {
    key: "succeeded",
    label: t("dashboard.succeeded"),
    phase: "Succeeded",
  },
  {
    key: "failed",
    label: t("dashboard.failed"),
    phase: "Failed",
  },
  {
    key: "suspended",
    label: t("dashboard.suspended"),
    phase: "Suspended",
  },
  {
    key: "pending",
    label: t("dashboard.pending"),
    phase: "Pending",
  },
]);
let disposed = false;
onMounted(loadDashboard);
onUnmounted(() => { disposed = true; });
async function loadDashboard() {
  loading.value = true;
  error.value = "";
  clusterError.value = "";
  try {
    const [s, t] = await Promise.all([api.getStats(), api.getTrend()]);
    if (disposed) return;
    stats.value = { ...stats.value, ...s };
    trendData.value = t;
    loaded.value = true;
  } catch (e) {
    if (disposed) return;
    const message = handleApiError(e);
    if (message !== null)
      error.value = errorState("dashboard.loadFailed", e);
    loaded.value = false;
  } finally {
    if (!disposed) loading.value = false;
  }
}
</script>
