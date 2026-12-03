import { computeElementTransform } from "../vendor/liquid-glass-webgl/renderer/methods-render-glass-transform.ts";
import { shadowBboxCss } from "../vendor/liquid-glass-webgl/renderer/methods-render-glass-geometry.ts";

// Touch/pen implicitly capture pointers and can report positions far outside
// the DOM button. Keep the upstream drag transform within its allocated frame.
export function buttonDragOverscan(bounds) {
  return Math.ceil(Math.min(bounds.width, bounds.height));
}

export function buttonDragExceeded(start, point, threshold = 6) {
  return (
    Math.abs(point.clientX - start.x) >= threshold ||
    Math.abs(point.clientY - start.y) >= threshold
  );
}

export function buttonPointerPosition(bounds, point, overscan = 0) {
  return {
    x: Math.max(
      -overscan,
      Math.min(bounds.width + overscan, point.clientX - bounds.left),
    ),
    y: Math.max(
      -overscan,
      Math.min(bounds.height + overscan, point.clientY - bounds.top),
    ),
  };
}

// Only layout and application labels are adapted here. Optical parameters,
// shadows, foreground drawing and press physics stay in the upstream source.
export function buttonFrame(width, height, shadow, overscan = 0) {
  const element = {
    kind: "button",
    isInteractive: true,
    rect: { x: 0, y: 0, w: width, h: height },
    cornerRadius: height / 2,
    outerShadow: shadow,
  };
  let reach = 0;
  // Measure the original transform and shadow, including spring overshoot
  // and dragging across the button. No guessed CSS shadow or 16px crop.
  for (const pressProgress of [0, 1.25]) {
    for (const dragX of [-overscan, 0, width + overscan]) {
      for (const dragY of [-overscan, 0, height + overscan]) {
        const transform = computeElementTransform.call(
          {},
          element,
          { pressProgress, dragX, dragY, startDragX: 0, startDragY: 0 },
          element.rect,
        );
        const box = shadowBboxCss(
          element,
          transform.sx,
          transform.sy,
          transform.sw,
          transform.sh,
          transform.scaleX,
          transform.scaleY,
          { outerShadow: true },
        );
        reach = Math.max(
          reach,
          -box.x,
          -box.y,
          box.x + box.w - width,
          box.y + box.h - height,
        );
      }
    }
  }
  const padding = Math.ceil(reach + 2);
  return {
    padding,
    width: Math.ceil(width + padding * 2),
    height: Math.ceil(height + padding * 2),
  };
}

export function packButtonFrames(frames, maxWidth = 1024) {
  let x = 0,
    y = 0,
    rowHeight = 0,
    width = 1;
  const cells = frames.map((frame) => {
    if (x && x + frame.width > maxWidth) {
      y += rowHeight;
      x = 0;
      rowHeight = 0;
    }
    const cell = { ...frame, x, y };
    x += frame.width;
    width = Math.max(width, x);
    rowHeight = Math.max(rowHeight, frame.height);
    return cell;
  });
  return { cells, width, height: Math.max(1, y + rowHeight) };
}

export function configureButton(template, id, cell, description) {
  return {
    ...template,
    id,
    rect: {
      x: cell.x + cell.padding,
      y: cell.y + cell.padding,
      w: description.width,
      h: description.height,
    },
    cornerRadius: description.height / 2,
    label: description.label,
    labelFontSizePx: description.fontSize,
    scroll: false,
    clipRect: { x: cell.x, y: cell.y, w: cell.width, h: cell.height },
  };
}
