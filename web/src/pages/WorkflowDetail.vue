<template>
  <div class="workflow-detail">
    <PageHeading
      :title="String(route.params.name)"
      back-to="/workflows"
      :back-label="t('nav.workflows')"
    >
      <div class="refresh-controls">
        <label
          ><input v-model="autoRefresh" type="checkbox" />
          {{ t("workflowDetail.autoRefresh") }}</label
        >
        <GlassButton
          :label="
            refreshing ? t('common.refreshing') : t('common.refresh')
          "
          :disabled="loading || refreshing"
          @click="fetchWorkflow()"
        />
      </div>
    </PageHeading>

    <div v-if="loading" class="loading">
      {{ t("workflowDetail.loading") }}
    </div>
    <NoCluster v-else-if="clusterError" :message="clusterError" />
    <GlassContainer v-else-if="error" class="error-msg" role="alert">{{
      formatError(error)
    }}</GlassContainer>

    <template v-else-if="workflow">
      <GlassContainer v-if="refreshError" class="warning" role="alert">
        {{
          t("workflowDetail.refreshFailed", {
            message: formatError(refreshError),
          })
        }}
      </GlassContainer>
      <GlassContainer as="section"
        class="card workflow-summary"
        aria-labelledby="workflow-info"
      >
        <h2 id="workflow-info">{{ t("workflowDetail.basicInfo") }}</h2>
        <dl class="summary-grid">
          <div>
            <dt>{{ t("workflowDetail.status") }}</dt>
            <dd>
              <span class="tag" :class="phaseClass(workflow.status?.phase)">{{
                workflow.status?.phase || t("workflowDetail.uninitialized")
              }}</span>
              <span v-if="workflow.metadata.deletionTimestamp" class="deleting"
                >{{ t("workflowDetail.deletingChildren") }}</span
              >
            </dd>
          </div>
          <div>
            <dt>{{ t("workflowDetail.nodeCount") }}</dt>
            <dd>{{ nodes.length }}</dd>
          </div>
          <div>
            <dt>{{ t("workflowDetail.maxParallel") }}</dt>
            <dd>
              {{ workflow.spec?.maxParallel || t("workflowDetail.unlimited") }}
            </dd>
          </div>
          <div>
            <dt>{{ t("workflowDetail.created") }}</dt>
            <dd>{{ formatTime(workflow.metadata.creationTimestamp) }}</dd>
          </div>
          <div>
            <dt>{{ t("workflowDetail.started") }}</dt>
            <dd>{{ formatTime(workflow.status?.startTime) }}</dd>
          </div>
          <div>
            <dt>{{ t("workflowDetail.completed") }}</dt>
            <dd>{{ formatTime(workflow.status?.completionTime) }}</dd>
          </div>
          <div v-if="workflow.status?.message" class="summary-message">
            <dt>{{ t("workflowDetail.message") }}</dt>
            <dd class="message">
              {{ workflow.status.message }}
            </dd>
          </div>
        </dl>
      </GlassContainer>

      <GlassContainer v-if="graph?.validationError" class="warning" role="alert">
        {{
          t("workflowDetail.validationFailed", {
            message: graph.validationError,
          })
        }}
      </GlassContainer>

      <WorkflowGraph :graph="graph" />

      <GlassContainer as="section" class="card" aria-labelledby="workflow-nodes">
        <h2 id="workflow-nodes">{{ t("workflowDetail.nodeStatus") }}</h2>
        <div v-if="nodes.length" class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>{{ t("workflowDetail.node") }}</th>
                <th>{{ t("workflowDetail.statusColumn") }}</th>
                <th>{{ t("workflowDetail.dependencies") }}</th>
                <th>{{ t("workflowDetail.failureBranch") }}</th>
                <th>{{ t("workflowDetail.childTask") }}</th>
                <th>{{ t("workflowDetail.startTime") }}</th>
                <th>{{ t("workflowDetail.completionTime") }}</th>
                <th>{{ t("workflowDetail.description") }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="node in nodes" :key="node.name">
                <td>{{ node.name }}</td>
                <td>
                  <span class="tag" :class="phaseClass(node.phase)">{{
                    node.phase || "Pending"
                  }}</span>
                </td>
                <td>{{ node.dependsOn?.join(", ") || "-" }}</td>
                <td>
                  {{
                    node.runOnFailure
                      ? t("workflowDetail.yes")
                      : t("workflowDetail.no")
                  }}
                </td>
                <td>
                  <template v-if="node.taskName">
                    <router-link
                      :to="{
                        name: 'TaskDetail',
                        params: { name: node.taskName },
                      }"
                      >{{ node.taskName }}</router-link
                    >
                    <router-link
                      class="log-link"
                      :to="{
                        name: 'TaskLogs',
                        params: { name: node.taskName },
                      }"
                      :aria-label="
                        t('workflowDetail.logAria', { name: node.name })
                      "
                      >{{ t("workflowDetail.logs") }}</router-link
                    >
                  </template>
                  <span v-else>-</span>
                </td>
                <td class="time-cell">{{ formatTime(node.startTime) }}</td>
                <td class="time-cell">{{ formatTime(node.completionTime) }}</td>
                <td class="message-cell">{{ node.message || "-" }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="empty">{{ t("workflowDetail.noNodes") }}</div>
      </GlassContainer>
    </template>
  </div>
</template>

<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { ref, computed, watch, onMounted, onBeforeUnmount } from "vue";
import { useRoute } from "vue-router";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import NoCluster from "@/components/NoCluster.vue";
import WorkflowGraph from "@/components/WorkflowGraph.vue";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import { errorState, formatDate, formatError, t } from "@/i18n";

const route = useRoute();
const { clusterError, handleApiError } = useClusterStatus();
const loading = ref(true);
const error = ref(null);
const refreshing = ref(false);
const refreshError = ref(null);
const autoRefresh = ref(true);
const workflow = ref(null);
const graph = ref(null);
const nodes = computed(() => graph.value?.nodes || []);
let requestId = 0;
let refreshTimer;

watch(
  () => route.params.name,
  () => fetchWorkflow(),
  { immediate: true },
);
onMounted(() => {
  refreshTimer = window.setInterval(() => {
    if (
      !autoRefresh.value ||
      document.hidden ||
      loading.value ||
      refreshing.value ||
      !workflow.value
    )
      return;
    const terminal = ["Succeeded", "Failed"].includes(
      workflow.value.status?.phase,
    );
    if (!terminal || workflow.value.metadata.deletionTimestamp)
      fetchWorkflow(true);
  }, 5000);
});
onBeforeUnmount(() => {
  requestId++;
  window.clearInterval(refreshTimer);
});

async function fetchWorkflow(background = false) {
  const currentRequest = ++requestId;
  if (background) {
    refreshing.value = true;
  } else {
    loading.value = true;
    refreshing.value = false;
    error.value = "";
    clusterError.value = "";
    workflow.value = null;
    graph.value = null;
  }
  try {
    const data = await api.getWorkflow(route.params.name);
    // 切换工作流后，忽略上一个详情请求的迟到响应。
    if (currentRequest !== requestId) return;
    workflow.value = data.workflow;
    graph.value = data.graph;
    refreshError.value = null;
  } catch (e) {
    if (currentRequest !== requestId) return;
    if (e.message === "workflow not found") {
      error.value = errorState("workflowDetail.notFound");
      workflow.value = null;
      graph.value = null;
    } else if (background) {
      refreshError.value = e;
    } else {
      const message = handleApiError(e);
      if (message !== null)
        error.value = errorState("workflowDetail.loadFailed", e);
    }
  } finally {
    if (currentRequest === requestId) {
      loading.value = false;
      refreshing.value = false;
    }
  }
}

function phaseClass(phase) {
  return (
    {
      Pending: "pending",
      Running: "running",
      Succeeded: "succeeded",
      Failed: "failed",
      Skipped: "skipped",
    }[phase] || "pending"
  );
}

function formatTime(value) {
  return formatDate(value, true);
}
</script>
