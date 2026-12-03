<template>
  <section class="authentication" :aria-label="t('auth.label')">
    <div class="auth-summary">
      <GlassButton
        ref="trigger"
        :label="hasAuthToken ? t('auth.configured') : t('auth.label')"
        aria-haspopup="dialog"
        :aria-expanded="expanded || authRequired"
        aria-controls="auth-settings-panel"
        @click="changeOpen(!expanded)"
      />
    </div>
    <PopupPanel
      id="auth-settings-panel"
      :open="expanded || authRequired"
      :anchor="trigger"
      panel-class="auth-popover"
      :label="t('auth.settings')"
      @dismiss="changeOpen(false)"
    >
      <form id="auth-settings" class="auth-form" @submit.prevent="apply">
        <div class="auth-form-heading">
          <strong>{{ t("auth.label") }}</strong>
          <button
            v-if="!authRequired"
            type="button"
            class="icon-button"
            :aria-label="t('auth.close')"
            @click="changeOpen(false)"
          >
            <AppIcon name="close" />
          </button>
        </div>
        <p v-if="authRequired" class="auth-error" role="alert">
          {{ t("auth.required") }}
        </p>
        <label for="serviceaccount-token">ServiceAccount Token</label>
        <input
          id="serviceaccount-token"
          v-model="draft"
          type="password"
          autofocus
          autocomplete="off"
          autocapitalize="off"
          :spellcheck="false"
          :placeholder="t('auth.placeholder')"
        />
        <p>
          {{ t("auth.help") }}
        </p>
        <p v-if="error" class="auth-error" role="alert">{{
          formatError(error)
        }}</p>
        <div class="auth-form-actions">
          <GlassButton
            type="submit"
            tone="accent"
            :label="t('auth.apply')"
            :disabled="!draft.trim()"
          />
          <GlassButton
            v-if="hasAuthToken"
            :label="t('auth.clear')"
            @click="clear"
          />
        </div>
      </form>
    </PopupPanel>
  </section>
</template>

<script setup>
import { ref } from "vue";
import PopupPanel from "@/components/PopupPanel.vue";
import AppIcon from "@/components/AppIcon.vue";
import GlassButton from "@/components/GlassButton.vue";
import { authRequired, hasAuthToken, setAuthToken } from "@/api/auth.js";
import { formatError, t } from "@/i18n";

const draft = ref("");
const expanded = ref(false);
const trigger = ref(null);
const error = ref(null);
function changeOpen(value) {
  expanded.value = value || authRequired.value;
}

function apply() {
  try {
    setAuthToken(draft.value);
    draft.value = "";
    error.value = null;
    expanded.value = false;
  } catch (e) {
    error.value = e;
  }
}

function clear() {
  draft.value = "";
  error.value = null;
  expanded.value = false;
  setAuthToken("");
}
</script>
