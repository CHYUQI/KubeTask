<template>
  <div class="workflow-list">
    <PageHeading :title="t('workflows.title')"
      ><GlassButton
        :label="t('workflows.create')"
        tone="accent"
        to="/workflows/create"
    /></PageHeading>
    <div class="filters">
      <div class="filter-fields">
        <BaseSelect
          v-model="filterPhase"
          :label="t('workflows.statusFilter')"
          :options="workflowPhases"
          :disabled="loading"
          @change="fetchWorkflows(1)"
        />
      </div>
      <div class="filter-actions">
        <span class="filter-caption">{{
          plural("common.workflowCount", total)
        }}</span>
        <GlassButton
          :label="t('common.refresh')"
          :disabled="loading"
          @click="fetchWorkflows(page)"
        />
      </div>
    </div>
    <div v-if="loading" class="loading">{{ t("common.loading") }}</div>
    <NoCluster v-else-if="clusterError" :message="clusterError" />
    <GlassContainer as="p" v-else-if="error" class="error-msg" role="alert">{{
      formatError(error)
    }}</GlassContainer>
    <template v-else>
      <GlassContainer v-if="workflows.length" class="table-panel">
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>{{ t("workflows.name") }}</th>
                <th>{{ t("workflows.status") }}</th>
                <th>{{ t("workflows.nodes") }}</th>
                <th>{{ t("workflows.maxParallel") }}</th>
                <th>{{ t("workflows.created") }}</th>
                <th>{{ t("workflows.started") }}</th>
                <th>{{ t("workflows.completed") }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="workflow in workflows" :key="workflow.metadata.name">
                <td>
                  <router-link
                    :to="{
                      name: 'WorkflowDetail',
                      params: { name: workflow.metadata.name },
                    }"
                    >{{ workflow.metadata.name }}</router-link
                  >
                </td>
                <td>
                  <span
                    class="tag"
                    :class="phaseClass(workflow.status?.phase)"
                    >{{
                      workflow.status?.phase || t("workflows.uninitialized")
                    }}</span
                  ><span
                    v-if="workflow.metadata.deletionTimestamp"
                    class="deleting"
                    >{{ t("workflows.deleting") }}</span
                  >
                </td>
                <td>{{ workflow.spec?.tasks?.length || 0 }}</td>
                <td>
                  {{ workflow.spec?.maxParallel || t("workflows.unlimited") }}
                </td>
                <td class="time-cell">
                  {{ formatTime(workflow.metadata.creationTimestamp) }}
                </td>
                <td class="time-cell">
                  {{ formatTime(workflow.status?.startTime) }}
                </td>
                <td class="time-cell">
                  {{ formatTime(workflow.status?.completionTime) }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </GlassContainer>
      <GlassContainer v-else class="empty">
        {{
          filterPhase
            ? t("workflows.emptyFiltered")
            : t("workflows.empty")
        }}<router-link v-if="!filterPhase" to="/workflows/create"
          >{{ t("workflows.createNow") }}</router-link
        >
      </GlassContainer>
      <div v-if="total > PAGE_SIZE" class="pager">
        <button :disabled="page <= 1" @click="fetchWorkflows(page - 1)">
          {{ t("common.previousPage") }}</button
        ><span>{{
          t("common.pageSummary", {
            page,
            pages: totalPages,
            count: total,
          })
        }}</span
        ><button
          :disabled="page >= totalPages"
          @click="fetchWorkflows(page + 1)"
        >
          {{ t("common.nextPage") }}
        </button>
      </div>
    </template>
  </div>
</template>
<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { ref, computed, onMounted } from "vue";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import BaseSelect from "@/components/BaseSelect.vue";
import { workflowPhases } from "@/components/select-options.js";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import NoCluster from "@/components/NoCluster.vue";
import { errorState, formatDate, formatError, plural, t } from "@/i18n";

const PAGE_SIZE = 10;
const { clusterError, handleApiError } = useClusterStatus();
const loading = ref(true);
const error = ref(null);
const workflows = ref([]);
const filterPhase = ref("");
const page = ref(1);
const total = ref(0);
const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / PAGE_SIZE)),
);

onMounted(() => fetchWorkflows(1));

async function fetchWorkflows(p) {
  loading.value = true;
  error.value = "";
  clusterError.value = "";
  try {
    const params = { page: p, pageSize: PAGE_SIZE };
    if (filterPhase.value) params.phase = filterPhase.value;
    const data = await api.listWorkflows(params);
    const lastPage = Math.max(1, Math.ceil(data.total / PAGE_SIZE));
    // 工作流被删除后，刷新时返回仍有数据的最后一页。
    if (p > lastPage) {
      await fetchWorkflows(lastPage);
      return;
    }
    workflows.value = data.items || [];
    total.value = data.total || 0;
    page.value = data.page || p;
  } catch (e) {
    const message = handleApiError(e);
    if (message !== null)
      error.value = errorState("workflows.loadFailed", e);
  } finally {
    loading.value = false;
  }
}

function phaseClass(phase) {
  return (
    {
      Pending: "pending",
      Running: "running",
      Succeeded: "succeeded",
      Failed: "failed",
    }[phase] || "pending"
  );
}

function formatTime(value) {
  return formatDate(value);
}
</script>
