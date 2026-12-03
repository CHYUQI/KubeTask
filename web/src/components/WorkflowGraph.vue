<template>
  <GlassContainer as="section" class="workflow-graph" aria-labelledby="dag-heading">
    <div class="graph-header">
      <h2 id="dag-heading">{{ t("graph.title") }}</h2>
      <div class="zoom-controls" :aria-label="t('graph.zoomAria')">
        <GlassButton
          label="−"
          :disabled="zoom <= MIN_ZOOM"
          :aria-label="t('graph.zoomOut')"
          @click="changeZoom(-0.1)"
        />
        <span>{{ Math.round(zoom * 100) }}%</span>
        <GlassButton
          label="+"
          :disabled="zoom >= MAX_ZOOM"
          :aria-label="t('graph.zoomIn')"
          @click="changeZoom(0.1)"
        />
        <GlassButton :label="t('graph.fit')" @click="fitGraph" />
      </div>
    </div>

    <div class="legend" :aria-label="t('graph.legendAria')">
      <span v-for="phase in phases" :key="phase" :class="phase.toLowerCase()"
        ><i></i>{{ phase }}</span
      >
      <span>{{ t("graph.dashedFailure") }}</span>
    </div>
    <p class="hint">{{ t("graph.hint") }}</p>

    <div v-if="!layout.nodes.length" class="empty">
      {{ t("graph.empty") }}
    </div>
    <div v-else ref="viewport" class="graph-viewport" :aria-label="t('graph.aria')">
      <div
        class="scaled-canvas"
        :style="{
          width: layout.width * zoom + 'px',
          height: layout.height * zoom + 'px',
        }"
      >
        <div
          class="graph-canvas"
          :style="{
            width: layout.width + 'px',
            height: layout.height + 'px',
            transform: `scale(${zoom})`,
          }"
        >
          <svg :width="layout.width" :height="layout.height" aria-hidden="true">
            <defs>
              <marker
                :id="arrowId"
                viewBox="0 0 10 10"
                refX="9"
                refY="5"
                markerWidth="7"
                markerHeight="7"
                orient="auto-start-reverse"
              >
                <path d="M 0 0 L 10 5 L 0 10 z" fill="#94a3b8" />
              </marker>
            </defs>
            <polyline
              v-for="edge in layout.edges"
              :key="edge.id"
              :points="edge.points"
              :class="{ 'failure-edge': edge.failureBranch }"
              :marker-end="`url(#${arrowId})`"
            />
          </svg>
          <GlassContainer as="button"
            v-for="node in layout.nodes"
            :key="node.name"
            class="graph-node"
            :class="[
              node.missing
                ? 'missing'
                : (node.phase || 'Pending').toLowerCase(),
              { selected: selectedName === node.name },
            ]"
            :style="{
              left: node.x + 'px',
              top: node.y + 'px',
              width: NODE_WIDTH + 'px',
              height: NODE_HEIGHT + 'px',
            }"
            :aria-label="
              t('graph.nodeAria', {
                name: node.name,
                phase: node.missing
                  ? t('graph.missing')
                  : node.phase || 'Pending',
              })
            "
            :aria-pressed="selectedName === node.name"
            :title="node.name"
            @click="selectedName = node.name"
          >
            <strong>{{ node.name }}</strong>
            <span>{{
              node.missing ? t("graph.missing") : node.phase || "Pending"
            }}</span>
            <small v-if="node.runOnFailure">{{
              t("workflowDetail.failureBranch")
            }}</small>
          </GlassContainer>
        </div>
      </div>
    </div>

    <GlassContainer v-if="selectedNode" class="node-detail" aria-live="polite">
      <h3>{{ selectedNode.name }}</h3>
      <p>
        {{
          t("graph.status", {
            phase: selectedNode.missing
              ? t("graph.missing")
              : selectedNode.phase || "Pending",
          })
        }}
      </p>
      <p>
        {{
          t("graph.dependencies", {
            dependencies: selectedNode.dependsOn?.join(", ") || "-",
          })
        }}
      </p>
      <p v-if="selectedNode.runOnFailure">
        {{ t("graph.failureExplanation") }}
      </p>
      <p v-if="selectedNode.message" class="node-message">
        {{ selectedNode.message }}
      </p>
      <div v-if="selectedNode.taskName" class="node-links">
        <router-link
          :to="{ name: 'TaskDetail', params: { name: selectedNode.taskName } }"
          >{{
            t("graph.viewChild", { name: selectedNode.taskName })
          }}</router-link
        >
        <router-link
          :to="{ name: 'TaskLogs', params: { name: selectedNode.taskName } }"
          >{{ t("graph.viewLogs") }}</router-link
        >
      </div>
    </GlassContainer>
  </GlassContainer>
</template>

<script setup>
import GlassContainer from "@/components/GlassContainer.vue";
import GlassButton from "@/components/GlassButton.vue";
import { ref, computed, watch, nextTick, onMounted, useId } from "vue";
import { layoutWorkflow, NODE_WIDTH, NODE_HEIGHT } from "@/workflow/layout";
import { t } from "@/i18n";

const props = defineProps({ graph: { type: Object, default: () => ({}) } });
const phases = ["Pending", "Running", "Succeeded", "Failed", "Skipped"];
const MIN_ZOOM = 0.25;
const MAX_ZOOM = 2;
const viewport = ref(null);
const zoom = ref(1);
const selectedName = ref("");
const arrowId = "dag-arrow-" + useId();
const layout = computed(() => layoutWorkflow(props.graph || {}));
const selectedNode = computed(() =>
  layout.value.nodes.find((node) => node.name === selectedName.value),
);

function changeZoom(delta) {
  zoom.value = Math.min(
    MAX_ZOOM,
    Math.max(MIN_ZOOM, Math.round((zoom.value + delta) * 100) / 100),
  );
}

function fitGraph() {
  if (!viewport.value || !layout.value.width) return;
  zoom.value = Math.max(
    MIN_ZOOM,
    Math.min(
      1,
      (viewport.value.clientWidth - 16) / layout.value.width,
      (viewport.value.clientHeight - 16) / layout.value.height,
    ),
  );
  viewport.value.scrollTo(0, 0);
}

onMounted(fitGraph);
// Status refreshes preserve the selected node and zoom; fit only if dimensions change.
watch(
  () => `${layout.value.width}:${layout.value.height}`,
  async () => {
    await nextTick();
    fitGraph();
  },
);
</script>

<style scoped>
.workflow-graph {
  padding: 24px;
  margin-bottom: 24px;
}
.graph-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 12px;
}
h2 {
  font-size: var(--text-section);
  line-height: 1.3;
  font-weight: 600;
  color: #1d1d1f;
}
.zoom-controls {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: var(--text-caption);
}
.zoom-controls .glass-button {
  min-width: 38px;
  padding: 0 12px;
}
.legend {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  font-size: var(--text-caption);
  color: #6e6e73;
}
.legend span {
  display: flex;
  align-items: center;
  gap: 5px;
}
.legend i {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: currentColor;
}
.hint {
  font-size: var(--text-caption);
  color: #6e6e73;
  margin: 12px 0 20px;
}
.graph-viewport {
  overflow: auto;
  height: clamp(280px, 48vh, 420px);
  border-radius: 24px;
}
.scaled-canvas {
  position: relative;
}
.graph-canvas {
  position: absolute;
  transform-origin: top left;
}
svg {
  position: absolute;
  inset: 0;
  pointer-events: none;
}
polyline {
  fill: none;
  stroke: #94a3b8;
  stroke-width: 2;
}
.failure-edge {
  stroke-dasharray: 6 4;
}
.graph-node {
  position: absolute;
  padding: 16px 20px;
  text-align: left;
  cursor: pointer;
  font-family: inherit;
}
.graph-node strong {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: var(--text-body);
}
.graph-node span {
  display: inline-block;
  margin-top: 8px;
  font-size: var(--text-caption);
}
.graph-node small {
  float: right;
  margin-top: 8px;
  font-size: var(--text-small);
}
.graph-node.selected,
.graph-node:focus-visible {
  outline: 3px solid #007aff80;
  outline-offset: 3px;
}
.pending {
  color: #6e6e73;
}
.running {
  color: #007aff;
}
.succeeded {
  color: #248a3d;
}
.failed {
  color: #d03535;
}
.skipped {
  color: #a96800;
}
.missing {
  color: #d03535;
}
.node-detail {
  margin-top: 20px;
  padding: 20px 24px;
  font-size: var(--text-control);
  overflow-wrap: anywhere;
}
h3 {
  font-size: var(--text-body);
  margin-bottom: 8px;
}
.node-detail p {
  margin-top: 6px;
}
.node-message {
  white-space: pre-wrap;
}
.node-links {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 12px;
}
.node-links a {
  color: #007aff;
}
.node-links a:hover {
  text-decoration: underline;
}
.empty {
  text-align: center;
  padding: 40px;
  color: #6e6e73;
}
@media (max-width: 600px) {
  .workflow-graph {
    padding: 20px;
  }
}
</style>
