<template>
  <div class="create-task page-compact">
    <PageHeading
      :title="t('taskForm.title')"
      back-to="/tasks"
      :back-label="t('nav.tasks')"
    />
    <GlassContainer v-if="error" class="error-msg">{{
      formatError(error)
    }}</GlassContainer>
    <NoCluster v-if="clusterError" :message="clusterError" />

    <div v-if="!clusterError" class="create-layout">
      <GlassContainer as="form" @submit.prevent="submit" class="form">
        <section class="form-section" aria-labelledby="task-basic-heading">
          <h2 id="task-basic-heading">{{ t("taskForm.basicInfo") }}</h2>
          <div class="form-row">
            <div class="form-group">
              <label for="task-name"
                >{{ t("taskForm.name") }}
                <span class="opt">{{ t("common.optional") }}</span></label
              >
              <input
                id="task-name"
                v-model="form.name"
                :placeholder="t('taskForm.autoGenerate')"
              />
            </div>

            <div class="form-group">
              <BaseSelect
                id="task-type"
                v-model="form.type"
                :label="t('taskForm.type')"
                :options="taskTypes"
              />
            </div>
          </div>

          <div class="form-group" v-if="form.type === 'Cron'">
            <label for="task-schedule">{{ t("taskForm.cronExpression") }}</label>
            <input
              id="task-schedule"
              v-model="form.schedule"
              placeholder="*/5 * * * *"
            />
            <p class="hint">{{ t("taskForm.cronHint") }}</p>
          </div>

          <div class="form-group" v-if="form.type === 'Cron'">
            <BaseSelect
              id="task-concurrency"
              v-model="form.concurrencyPolicy"
              :label="t('taskForm.concurrencyPolicy')"
              :options="concurrencyPolicies"
            />
          </div>

          <div class="form-group" v-if="form.type === 'Delay'">
            <label for="task-delay">{{ t("taskForm.delayDuration") }}</label>
            <input id="task-delay" v-model="form.delay" placeholder="5m" />
            <p class="hint">{{ t("taskForm.delayFormat") }}</p>
          </div>
        </section>

        <section class="form-section" aria-labelledby="task-container-heading">
          <h2 id="task-container-heading">{{ t("taskForm.container") }}</h2>
          <div class="form-group">
            <label for="task-image"
              >{{ t("taskForm.image") }} <span class="req">*</span></label
            >
            <input
              id="task-image"
              v-model="form.image"
              placeholder="busybox:latest"
              required
            />
          </div>

          <div class="form-row">
            <div class="form-group">
              <label for="task-command">{{ t("taskForm.command") }}</label>
              <input
                id="task-command"
                v-model="form.command"
                placeholder="echo,hello"
              />
            </div>
            <div class="form-group">
              <label for="task-args">{{ t("taskForm.args") }}</label>
              <input
                id="task-args"
                v-model="form.args"
                placeholder="arg1,arg2"
              />
            </div>
          </div>

          <div class="form-group">
            <label for="task-env"
              >{{ t("taskForm.env") }}
              <span class="opt">{{ t("common.optional") }}</span></label
            >
            <textarea
              id="task-env"
              v-model="form.envText"
              rows="3"
              placeholder="ENV=production&#10;LOG_LEVEL=debug"
            ></textarea>
            <p class="hint">{{ t("taskForm.envHint") }}</p>
          </div>
        </section>

        <details class="form-disclosure">
          <summary>{{ t("taskForm.runtimeOptions") }}</summary>
          <div class="form-row form-row-three">
            <div class="form-group">
              <label for="task-retries">{{ t("taskForm.retries") }}</label>
              <input
                id="task-retries"
                v-model.number="form.backoffLimit"
                type="number"
                min="0"
              />
            </div>
            <div class="form-group">
              <label for="task-deadline">{{ t("taskForm.timeoutSeconds") }}</label>
              <input
                id="task-deadline"
                v-model.number="form.activeDeadlineSeconds"
                type="number"
                min="0"
              />
            </div>
            <div class="form-group">
              <label for="task-ttl">{{ t("taskForm.ttlSeconds") }}</label>
              <input
                id="task-ttl"
                v-model.number="form.ttlSecondsAfterFinished"
                type="number"
                min="0"
              />
            </div>
          </div>
        </details>

        <div class="form-actions">
          <GlassButton
            type="submit"
            tone="accent"
            :label="submitting ? t('common.creating') : t('tasks.create')"
            :disabled="submitting"
          />
        </div>
      </GlassContainer>
    </div>
  </div>
</template>

<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import { reactive, ref } from "vue";
import PageHeading from "@/components/PageHeading.vue";
import GlassButton from "@/components/GlassButton.vue";
import BaseSelect from "@/components/BaseSelect.vue";
import { taskTypes, concurrencyPolicies } from "@/components/select-options.js";
import { useRouter } from "vue-router";
import { api } from "@/api";
import { useClusterStatus } from "@/composables/cluster";
import NoCluster from "@/components/NoCluster.vue";
import { errorState, formatError, t } from "@/i18n";

const router = useRouter();
const { clusterError, handleApiError } = useClusterStatus();
const error = ref(null);
const submitting = ref(false);

const form = reactive({
  name: "",
  type: "OneTime",
  schedule: "",
  concurrencyPolicy: "Allow",
  delay: "",
  image: "",
  command: "",
  args: "",
  envText: "",
  backoffLimit: 3,
  activeDeadlineSeconds: null,
  ttlSecondsAfterFinished: 60,
});

async function submit() {
  if (!form.image.trim()) {
    error.value = errorState("taskForm.imageRequired");
    return;
  }
  if (form.type === "Cron" && !form.schedule.trim()) {
    error.value = errorState("taskForm.cronRequired");
    return;
  }
  if (form.type === "Delay" && !form.delay.trim()) {
    error.value = errorState("taskForm.delayRequired");
    return;
  }

  submitting.value = true;
  error.value = "";

  try {
    const spec = {
      type: form.type,
      image: form.image.trim(),
      command: parseList(form.command),
      args: parseList(form.args),
      backoffLimit: form.backoffLimit || 3,
    };

    if (form.type === "Cron") {
      spec.schedule = form.schedule.trim();
      spec.concurrencyPolicy = form.concurrencyPolicy;
    }
    if (form.type === "Delay") spec.delay = form.delay.trim();
    if (form.activeDeadlineSeconds)
      spec.activeDeadlineSeconds = form.activeDeadlineSeconds;
    if (form.ttlSecondsAfterFinished)
      spec.ttlSecondsAfterFinished = form.ttlSecondsAfterFinished;

    const envLines = form.envText.trim().split("\n").filter(Boolean);
    if (envLines.length > 0) {
      spec.env = envLines.map((line) => {
        const [name, ...rest] = line.split("=");
        return { name: name.trim(), value: rest.join("=").trim() };
      });
    }

    const body = {
      metadata: form.name.trim() ? { name: form.name.trim() } : {},
      spec,
    };

    await api.createTask(body);
    router.push("/tasks");
  } catch (e) {
    if (handleApiError(e) !== null) {
      error.value = errorState("taskForm.createFailed", e);
    }
  } finally {
    submitting.value = false;
  }
}

function parseList(s) {
  if (!s || !s.trim()) return null;
  return s
    .split(",")
    .map((x) => x.trim())
    .filter(Boolean);
}
</script>
