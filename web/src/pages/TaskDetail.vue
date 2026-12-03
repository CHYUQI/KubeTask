<template>
  <div class="detail">
    <PageHeading
      :title="String(route.params.name)"
      back-to="/tasks"
      :back-label="t('nav.tasks')"
    >
      <template v-if="task && !loading">
        <GlassButton
          :label="t('taskDetail.trigger')"
          tone="accent"
          @click="doTrigger"
          :disabled="acting"
        />
        <GlassButton
          :label="t('taskDetail.viewLogs')"
          :to="'/tasks/' + task.metadata.name + '/logs'"
        />
        <ActionMenu
          :items="[
            {
              label: task.spec?.suspend
                ? t('taskDetail.resume')
                : t('taskDetail.pause'),
              disabled: acting,
              action: task.spec?.suspend ? doResume : doSuspend,
            },
            {
              label: t('taskDetail.delete'),
              danger: true,
              disabled: acting,
              action: doDelete,
            },
          ]"
        />
      </template>
    </PageHeading>
    <div v-if="loading" class="loading">{{ t("common.loading") }}</div>
    <NoCluster v-else-if="clusterError" :message="clusterError" />
    <GlassContainer v-else-if="error" class="error-msg">{{
      formatError(error)
    }}</GlassContainer>

    <template v-else-if="task">
      <div class="row">
        <!-- 基本信息 -->
        <GlassContainer class="card">
          <h2>{{ t("taskDetail.basicInfo") }}</h2>
          <dl>
            <dt>{{ t("taskDetail.type") }}</dt>
            <dd>
              <span class="tag type">{{ task.spec?.type }}</span>
            </dd>
            <dt>{{ t("taskDetail.status") }}</dt>
            <dd>
              <span class="tag" :class="phaseClass(task.status?.phase)">{{
                task.status?.phase || "Pending"
              }}</span>
            </dd>
            <dt>{{ t("taskDetail.image") }}</dt>
            <dd>
              <code>{{ task.spec?.image }}</code>
            </dd>
            <dt v-if="task.spec?.command">{{ t("taskDetail.command") }}</dt>
            <dd v-if="task.spec?.command">
              <code>{{ task.spec.command.join(" ") }}</code>
            </dd>
            <dt v-if="task.spec?.schedule">Cron</dt>
            <dd v-if="task.spec?.schedule">
              <code>{{ task.spec.schedule }}</code>
            </dd>
            <dt v-if="task.spec?.delay">{{ t("taskDetail.delay") }}</dt>
            <dd v-if="task.spec?.delay">
              <code>{{ task.spec.delay }}</code>
            </dd>
            <dt>{{ t("taskDetail.success") }}</dt>
            <dd class="green">{{ task.status?.succeeded || 0 }}</dd>
            <dt>{{ t("taskDetail.failed") }}</dt>
            <dd class="red">{{ task.status?.failed || 0 }}</dd>
            <dt>{{ t("taskDetail.created") }}</dt>
            <dd>{{ formatTime(task.metadata.creationTimestamp) }}</dd>
            <dt v-if="task.status?.lastStartTime">
              {{ t("taskDetail.lastRun") }}
            </dt>
            <dd v-if="task.status?.lastStartTime">
              {{ formatTime(task.status.lastStartTime) }}
            </dd>
            <dt v-if="task.status?.lastCompletionTime">
              {{ t("taskDetail.lastCompleted") }}
            </dt>
            <dd v-if="task.status?.lastCompletionTime">
              {{ formatTime(task.status.lastCompletionTime) }}
            </dd>
          </dl>
        </GlassContainer>

        <!-- YAML 预览 -->
        <GlassContainer class="card">
          <h2>YAML</h2>
          <pre class="yaml">{{ yamlPreview }}</pre>
        </GlassContainer>
      </div>

      <!-- 执行历史 -->
      <GlassContainer
        class="card"
        v-if="task.status?.executionHistory?.length"
      >
        <h2>{{ t("taskDetail.executionHistory") }}</h2>
        <div class="table-wrap">
          <table>
            <thead>
              <tr>
                <th>{{ t("taskDetail.job") }}</th>
                <th>{{ t("taskDetail.startTime") }}</th>
                <th>{{ t("taskDetail.endTime") }}</th>
                <th>{{ t("taskDetail.result") }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="rec in task.status.executionHistory.slice().reverse()"
                :key="rec.jobName"
              >
                <td>
                  <code>{{ rec.jobName }}</code>
                </td>
                <td>{{ formatTime(rec.startTime) }}</td>
                <td>{{ formatTime(rec.stopTime) }}</td>
                <td>
                  <span class="tag" :class="phaseClass(rec.phase)">{{
                    rec.phase
                  }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </GlassContainer>
    </template>
  </div>
</template>

<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { ref, computed, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import NoCluster from "@/components/NoCluster.vue";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import ActionMenu from "@/components/ActionMenu.vue";
import { errorState, formatDate, formatError, t } from "@/i18n";

const route = useRoute();
const router = useRouter();
const { clusterError, handleApiError } = useClusterStatus();

const loading = ref(true);
const error = ref(null);
const acting = ref(false);
const task = ref(null);

const yamlPreview = computed(() => {
  if (!task.value) return "";
  return `apiVersion: kubetask.kubetask.io/v1
kind: Task
metadata:
  name: ${task.value.metadata.name}
  creationTimestamp: ${formatTime(task.value.metadata.creationTimestamp)}
spec:
  type: ${task.value.spec?.type}
  image: ${task.value.spec?.image}
  ${task.value.spec?.command ? "command:\n" + task.value.spec.command.map((c) => "    - " + c).join("\n") : "command: []"}
  backoffLimit: ${task.value.spec?.backoffLimit || 3}
status:
  phase: ${task.value.status?.phase || "Pending"}
  succeeded: ${task.value.status?.succeeded || 0}
  failed: ${task.value.status?.failed || 0}`;
});

onMounted(() => fetchTask());

async function fetchTask() {
  loading.value = true;
  try {
    task.value = await api.getTask(route.params.name);
  } catch (e) {
    if (handleApiError(e) !== null)
      error.value = errorState("taskDetail.loadFailed", e);
  } finally {
    loading.value = false;
  }
}

async function doAction(action) {
  acting.value = true;
  try {
    await action();
    await fetchTask();
  } catch (e) {
    if (handleApiError(e) !== null)
      error.value = errorState("taskDetail.actionFailed", e);
  } finally {
    acting.value = false;
  }
}
function doTrigger() {
  doAction(() => api.triggerTask(route.params.name));
}
function doSuspend() {
  doAction(() => api.suspendTask(route.params.name));
}
function doResume() {
  doAction(() => api.resumeTask(route.params.name));
}
function doDelete() {
  if (!confirm(t("taskDetail.confirmDelete"))) return;
  doAction(async () => {
    await api.deleteTask(route.params.name);
    router.push("/tasks");
  });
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
  return formatDate(time, true);
}
</script>
