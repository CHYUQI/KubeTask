<template>
  <div class="workflow-create page-compact">
    <PageHeading
      :title="t('workflowForm.title')"
      back-to="/workflows"
      :back-label="t('nav.workflows')"
    />
    <GlassContainer as="form" class="form" @submit.prevent="submit">
      <div class="form-section">
        <h2>{{ t("workflowForm.basicInfo") }}</h2>
        <div class="form-row">
          <div class="form-group">
            <label for="workflow-name"
              >{{ t("workflowForm.name") }}
              <span class="opt">{{ t("common.optional") }}</span></label
            ><input
              id="workflow-name"
              v-model="name"
              :placeholder="t('workflowForm.autoGenerate')"
              :disabled="submitting"
            />
          </div>
          <div class="form-group">
            <label for="workflow-parallel">{{
              t("workflowForm.maxParallel")
            }}</label
            ><input
              id="workflow-parallel"
              v-model.number="maxParallel"
              type="number"
              min="0"
              step="1"
              required
              :disabled="submitting"
            />
            <p class="hint">{{ t("workflowForm.maxParallelHint") }}</p>
          </div>
        </div>
      </div>
      <div class="form-section">
        <h2>{{ t("workflowForm.nodes") }}</h2>
        <div class="form-group">
          <label for="workflow-tasks">{{ t("workflowForm.nodeJson") }}</label
          ><textarea
            id="workflow-tasks"
            v-model="tasksJSON"
            class="code-input"
            rows="18"
            spellcheck="false"
            required
            :disabled="submitting"
          />
          <p class="hint">
            {{ t("workflowForm.nodeHint") }}
          </p>
        </div>
        <details class="template-options">
          <summary>{{ t("workflowForm.templateOptional") }}</summary>
          <div class="form-group">
            <label for="workflow-templates">{{
              t("workflowForm.templateJson")
            }}</label
            ><textarea
              id="workflow-templates"
              v-model="templatesJSON"
              class="code-input"
              rows="6"
              spellcheck="false"
              :disabled="submitting"
            />
          </div>
        </details>
      </div>
      <NoCluster v-if="clusterError" :message="clusterError" />
      <GlassContainer as="p" v-if="error" class="error-msg" role="alert">{{
        formatError(error)
      }}</GlassContainer>
      <div class="form-actions">
        <span class="hint">{{ t("workflowForm.startsOnCreate") }}</span
        ><GlassButton
          type="submit"
          tone="accent"
          :label="submitting ? t('common.creating') : t('workflows.create')"
          :disabled="submitting"
        />
      </div>
    </GlassContainer>
  </div>
</template>

<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { onUnmounted, ref } from "vue";
import { useRouter } from "vue-router";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import NoCluster from "@/components/NoCluster.vue";
import { errorState, formatError, t } from "@/i18n";

const router = useRouter();
const { clusterError, handleApiError } = useClusterStatus();
const name = ref(""),
  maxParallel = ref(0),
  error = ref(null),
  submitting = ref(false);
const tasksJSON = ref(
  JSON.stringify(
    [
      {
        name: "prepare",
        taskSpec: {
          type: "OneTime",
          image: "busybox:1.37",
          command: ["sh", "-c", "echo prepare"],
        },
      },
      {
        name: "run",
        dependsOn: ["prepare"],
        taskSpec: {
          type: "OneTime",
          image: "busybox:1.37",
          command: ["sh", "-c", "echo run"],
        },
      },
    ],
    null,
    2,
  ),
);
const templatesJSON = ref("{}");
let disposed = false;
onUnmounted(() => {
  disposed = true;
});

async function submit() {
  if (submitting.value) return;
  error.value = "";
  clusterError.value = "";
  let tasks, templates;
  try {
    tasks = JSON.parse(tasksJSON.value);
  } catch {
    error.value = errorState("workflowForm.invalidJson");
    return;
  }
  if (!Array.isArray(tasks) || !tasks.length) {
    error.value = errorState("workflowForm.emptyArray");
    return;
  }
  try {
    templates = JSON.parse(templatesJSON.value || "{}");
  } catch {
    error.value = errorState("workflowForm.invalidTemplateJson");
    return;
  }
  if (!templates || Array.isArray(templates) || typeof templates !== "object") {
    error.value = errorState("workflowForm.templateObject");
    return;
  }
  const spec = { maxParallel: maxParallel.value, tasks };
  if (Object.keys(templates).length) spec.taskTemplates = templates;
  const body = {
    metadata: name.value.trim() ? { name: name.value.trim() } : {},
    spec,
  };
  submitting.value = true;
  try {
    const workflow = await api.createWorkflow(body);
    if (!disposed)
      router.push(
        workflow.metadata?.name
          ? { name: "WorkflowDetail", params: { name: workflow.metadata.name } }
          : { name: "WorkflowList" },
      );
  } catch (e) {
    if (!disposed) {
      const message = handleApiError(e);
      if (message !== null)
        error.value = errorState("workflowForm.createFailed", e);
    }
  } finally {
    if (!disposed) submitting.value = false;
  }
}
</script>
