import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

const read = (path) => readFile(new URL(path, import.meta.url), "utf8");

test("button interaction keeps drag capture, click suppression and vertical panning", async () => {
  const [button, styles] = await Promise.all([
    read("../src/components/GlassButton.vue"),
    read("../src/styles/glass.css"),
  ]);
  assert.match(button, /@click\.capture="guardClick"/);
  assert.match(button, /setPointerCapture\?\.\(event\.pointerId\)/);
  assert.match(button, /buttonDragExceeded\(pointerStart, event\)/);
  assert.match(styles, /\.glass-button\s*\{[\s\S]*?touch-action:\s*pan-y;/);
  assert.match(
    styles,
    /\.glass-button\[disabled\]\s*\{[\s\S]*?cursor:\s*not-allowed;/,
  );
});

test("narrow toolbar keeps navigation on its own row and language fixed at lower left", async () => {
  const [responsive, styles] = await Promise.all([
    read("../src/styles/responsive.css"),
    read("../src/styles/glass.css"),
  ]);
  assert.match(
    responsive,
    /\.app-toolbar \.liquid-nav\s*\{[\s\S]*?grid-row:\s*2;/,
  );
  assert.match(
    styles,
    /\.language-switch\.floating-language\s*\{[\s\S]*?position:\s*fixed;/,
  );
});
