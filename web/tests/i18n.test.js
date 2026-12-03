import test, { afterEach } from "node:test";
import assert from "node:assert/strict";
import { messages } from "../src/i18n/messages.js";
import {
  currentLocale,
  errorState,
  formatError,
  formatDate,
  plural,
  setLocale,
  t,
} from "../src/i18n/index.js";

afterEach(() => setLocale("zh-CN"));

test("Chinese and English catalogs keep the same message keys", () => {
  assert.deepEqual(
    Object.keys(messages.en).sort(),
    Object.keys(messages["zh-CN"]).sort(),
  );
});

test("locale changes translate text, counts and time formatting", () => {
  setLocale("zh-CN");
  assert.equal(t("nav.overview"), "总览");
  assert.equal(plural("common.taskCount", 2), "2 个任务");

  setLocale("en");
  assert.equal(currentLocale.value, "en");
  assert.equal(t("nav.overview"), "Overview");
  assert.equal(t("tasks.viewDetails", { name: "nightly" }), "View details for nightly");
  assert.equal(plural("common.taskCount", 1), "1 task");
  assert.equal(plural("common.taskCount", 2), "2 tasks");
  assert.match(formatDate("2026-12-02T12:34:00Z"), /12\/02|December|Dec/);
});

test("stored errors follow the active locale and preserve backend detail", () => {
  const localized = Object.assign(new Error("errors.forbidden"), {
    translationKey: "errors.forbidden",
  });
  const state = errorState("tasks.loadFailed", localized);
  setLocale("zh-CN");
  assert.equal(formatError(state), "加载任务列表失败：没有执行此操作的权限");
  setLocale("en");
  assert.equal(
    formatError(state),
    "Failed to load tasks: You do not have permission to perform this action",
  );
  assert.equal(
    formatError(errorState("tasks.loadFailed", new Error("backend detail"))),
    "Failed to load tasks: backend detail",
  );
});
