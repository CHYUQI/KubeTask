import { computed, readonly, ref } from "vue";
import { messages } from "./messages.js";

const STORAGE_KEY = "kubetask.locale";
const supported = new Set(["zh-CN", "en"]);

function storedLocale() {
  try {
    const value = globalThis.localStorage?.getItem(STORAGE_KEY);
    return supported.has(value) ? value : "zh-CN";
  } catch {
    return "zh-CN";
  }
}

const activeLocale = ref(storedLocale());

export const currentLocale = readonly(activeLocale);
export const localeTag = computed(() => activeLocale.value);

export function t(key, params = {}) {
  const active = messages[activeLocale.value] || messages["zh-CN"];
  const template = active[key] ?? messages["zh-CN"][key] ?? key;
  return template.replace(/\{(\w+)\}/g, (match, name) =>
    params[name] === undefined ? match : String(params[name]),
  );
}

export function plural(key, count, params = {}) {
  const suffix = Number(count) === 1 ? "one" : "other";
  return t(`${key}.${suffix}`, { ...params, count });
}

export function setLocale(value) {
  const next = supported.has(value) ? value : "zh-CN";
  activeLocale.value = next;
  try {
    globalThis.localStorage?.setItem(STORAGE_KEY, next);
  } catch {
    // Language preference remains active for this page when storage is unavailable.
  }
  applyDocumentLocale();
}

export function toggleLocale() {
  setLocale(activeLocale.value === "zh-CN" ? "en" : "zh-CN");
}

export function formatDate(value, withSeconds = false) {
  if (!value) return "-";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "-";
  return date.toLocaleString(activeLocale.value, {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    ...(withSeconds ? { second: "2-digit" } : {}),
  });
}

export function errorState(key, detail = null, params = {}) {
  return { key, detail, params };
}

export function formatError(value) {
  if (!value) return "";
  if (typeof value === "string") return value;
  if (value.translationKey)
    return t(value.translationKey, value.translationParams || {});
  if (value.key)
    return t(value.key, {
      ...value.params,
      message: formatError(value.detail),
    });
  return value.message ? String(value.message) : String(value);
}

function applyDocumentLocale() {
  if (typeof document === "undefined") return;
  document.documentElement.lang = activeLocale.value;
  document.title = t("app.title");
  document
    .querySelector('meta[name="description"]')
    ?.setAttribute("content", t("app.description"));
}

applyDocumentLocale();
