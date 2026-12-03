<template>
  <div class="task-list">
    <PageHeading :title="t('tasks.title')"
      ><GlassButton :label="t('tasks.create')" tone="accent" to="/tasks/create"
    /></PageHeading>
    <div class="filters">
      <div class="filter-fields">
        <BaseSelect
          v-model="filterType"
          :label="t('tasks.typeFilter')"
          :options="taskTypeFilters"
          :disabled="loading"
          @change="fetchTasks(1)"
        />
        <BaseSelect
          v-model="filterPhase"
          :label="t('tasks.statusFilter')"
          :options="taskPhases"
          :disabled="loading"
          @change="fetchTasks(1)"
        />
      </div>
      <div class="filter-actions">
        <span class="filter-caption">{{
          plural("common.taskCount", total)
        }}</span>
        <GlassButton
          :label="t('common.refresh')"
          :disabled="loading"
          @click="fetchTasks(page)"
        />
      </div>
    </div>
    <div v-if="loading" class="loading">{{ t("common.loading") }}</div>
    <NoCluster v-else-if="clusterError" :message="clusterError" />
    <template v-else>
      <GlassContainer as="p" v-if="error" class="error-msg" role="alert">{{
        formatError(error)
      }}</GlassContainer>
      <GlassContainer v-if="tasks.length" class="table-panel">
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>{{ t("tasks.name") }}</th>
                <th>{{ t("tasks.type") }}</th>
                <th>{{ t("tasks.status") }}</th>
                <th>{{ t("tasks.image") }}</th>
                <th>{{ t("tasks.lastRun") }}</th>
                <th>{{ t("tasks.successFailure") }}</th>
                <th>{{ t("tasks.actions") }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="task in tasks" :key="task.metadata.name">
                <td>
                  <router-link
                    :to="{
                      name: 'TaskDetail',
                      params: { name: task.metadata.name },
                    }"
                    class="resource-name"
                    :title="task.metadata.name"
                    >{{ task.metadata.name }}</router-link
                  >
                </td>
                <td>
                  <span class="tag type">{{ task.spec?.type }}</span>
                </td>
                <td>
                  <span class="tag" :class="phaseClass(task.status?.phase)">{{
                    task.status?.phase || "Pending"
                  }}</span>
                </td>
                <td class="img-cell" :title="task.spec?.image">
                  {{ task.spec?.image }}
                </td>
                <td class="time-cell">
                  {{ formatTime(task.status?.lastStartTime) }}
                </td>
                <td class="count-cell">
                  <span class="green">{{ task.status?.succeeded || 0 }}</span> /
                  <span class="red">{{ task.status?.failed || 0 }}</span>
                </td>
                <td class="actions">
                  <router-link
                    class="compact-action"
                    :to="{
                      name: 'TaskDetail',
                      params: { name: task.metadata.name },
                    }"
                    :aria-label="
                      t('tasks.viewDetails', { name: task.metadata.name })
                    "
                    >{{ t("common.view") }}</router-link
                  >
                  <button
                    :disabled="acting === task.metadata.name"
                    @click="doTrigger(task)"
                    :title="t('tasks.trigger')"
                    :aria-label="t('tasks.triggerTask')"
                  >
                    <AppIcon name="play" /></button
                  ><button
                    v-if="task.spec?.suspend"
                    :disabled="acting === task.metadata.name"
                    @click="doResume(task)"
                    :title="t('tasks.resume')"
                    :aria-label="t('tasks.resumeTask')"
                  >
                    <AppIcon name="refresh" /></button
                  ><button
                    v-else
                    :disabled="acting === task.metadata.name"
                    @click="doSuspend(task)"
                    :title="t('tasks.pause')"
                    :aria-label="t('tasks.pauseTask')"
                  >
                    <AppIcon name="pause" /></button
                  ><router-link
                    :to="{
                      name: 'TaskLogs',
                      params: { name: task.metadata.name },
                    }"
                    class="btn-link"
                    :title="t('tasks.logs')"
                    :aria-label="t('tasks.viewLogs')"
                    ><AppIcon name="logs" /></router-link
                  ><button
                    :disabled="acting === task.metadata.name"
                    @click="doDelete(task)"
                    class="danger"
                    :title="t('tasks.delete')"
                    :aria-label="t('tasks.deleteTask')"
                  >
                    <AppIcon name="trash" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </GlassContainer>
      <GlassContainer v-else-if="!error" class="empty">
        {{ t("tasks.empty")
        }}<router-link to="/tasks/create">{{ t("tasks.createNow") }}</router-link>
      </GlassContainer>
      <div v-if="total > PAGE_SIZE" class="pager">
        <button :disabled="page <= 1" @click="fetchTasks(page - 1)">
          {{ t("common.previousPage") }}</button
        ><span>{{
          t("common.pageSummary", {
            page,
            pages: totalPages,
            count: total,
          })
        }}</span
        ><button :disabled="page >= totalPages" @click="fetchTasks(page + 1)">
          {{ t("common.nextPage") }}
        </button>
      </div>
    </template>
  </div>
</template>
<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { ref, computed, onMounted } from "vue";
import { useRoute } from "vue-router";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import AppIcon from "@/components/AppIcon.vue";
import BaseSelect from "@/components/BaseSelect.vue";
import { taskTypeFilters, taskPhases } from "@/components/select-options.js";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import NoCluster from "@/components/NoCluster.vue";
import { errorState, formatDate, formatError, plural, t } from "@/i18n";

const { clusterError, handleApiError } = useClusterStatus();

const PAGE_SIZE = 10;

const loading = ref(true);
const error = ref(null);
const acting = ref("");
const tasks = ref([]);
const page = ref(1);
const total = ref(0);
const filterType = ref("");
const route = useRoute();
const filterPhase = ref(
  ["Pending", "Running", "Succeeded", "Failed", "Suspended"].includes(
    route.query.phase,
  )
    ? route.query.phase
    : "",
);

const totalPages = computed(() => Math.ceil(total.value / PAGE_SIZE));

onMounted(() => fetchTasks(1));

async function fetchTasks(p) {
  loading.value = true;
  error.value = "";
  clusterError.value = "";
  try {
    const params = { page: p, pageSize: PAGE_SIZE };
    if (filterType.value) params.type = filterType.value;
    if (filterPhase.value) params.phase = filterPhase.value;
    const data = await api.listTasks(params);
    tasks.value = data.items || [];
    total.value = data.total || 0;
    page.value = data.page || p;
  } catch (e) {
    if (handleApiError(e) !== null) {
      error.value = errorState("tasks.loadFailed", e);
    }
  } finally {
    loading.value = false;
  }
}

async function doAction(task, action) {
  acting.value = task.metadata.name;
  try {
    await action(task);
    await fetchTasks(page.value);
  } catch (e) {
    error.value = errorState("tasks.actionFailed", e);
  } finally {
    acting.value = "";
  }
}

function doTrigger(task) {
  if (!confirm(t("tasks.confirmTrigger", { name: task.metadata.name })))
    return;
  doAction(task, (item) => api.triggerTask(item.metadata.name));
}
function doSuspend(task) {
  doAction(task, (item) => api.suspendTask(item.metadata.name));
}
function doResume(task) {
  doAction(task, (item) => api.resumeTask(item.metadata.name));
}
function doDelete(task) {
  if (!confirm(t("tasks.confirmDelete", { name: task.metadata.name }))) return;
  doAction(task, (item) => api.deleteTask(item.metadata.name));
}

function phaseClass(phase) {
  const map = {
    Running: "running",
    Succeeded: "succeeded",
    Failed: "failed",
    Suspended: "suspended",
    Pending: "pending",
  };
  return map[phase] || "pending";
}

function formatTime(time) {
  return formatDate(time);
}
</script>
