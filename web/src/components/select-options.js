import { computed } from "vue";
import { t } from "../i18n/index.js";

export const taskTypes = computed(() => [
  {
    value: "OneTime",
    label: t("taskTypes.oneTime"),
    description: t("taskTypes.oneTimeDescription"),
  },
  {
    value: "Cron",
    label: t("taskTypes.cron"),
    description: t("taskTypes.cronDescription"),
  },
  {
    value: "Delay",
    label: t("taskTypes.delay"),
    description: t("taskTypes.delayDescription"),
  },
]);

export const taskTypeFilters = computed(() => [
  { value: "", label: t("taskTypes.all") },
  ...taskTypes.value,
]);

export const taskPhases = computed(() => [
  { value: "", label: t("phases.all") },
  { value: "Pending", label: t("phases.pending"), description: "Pending" },
  { value: "Running", label: t("phases.running"), description: "Running" },
  {
    value: "Succeeded",
    label: t("phases.succeeded"),
    description: "Succeeded",
  },
  { value: "Failed", label: t("phases.failed"), description: "Failed" },
  {
    value: "Suspended",
    label: t("phases.suspended"),
    description: "Suspended",
  },
]);

export const workflowPhases = computed(() =>
  taskPhases.value.filter((option) => option.value !== "Suspended"),
);

export const concurrencyPolicies = computed(() => [
  {
    value: "Allow",
    label: t("concurrency.allow"),
    description: t("concurrency.allowDescription"),
  },
  {
    value: "Forbid",
    label: t("concurrency.forbid"),
    description: t("concurrency.forbidDescription"),
  },
  {
    value: "Replace",
    label: t("concurrency.replace"),
    description: t("concurrency.replaceDescription"),
  },
]);
