import type { Rect } from "./previewmark";

// Section comments capture the selection itself. Arrows include nearby row labels.
export function annotationCrop(frame: DOMRect, mark: Rect, scale: number, width: number, height: number, kind: "section" | "arrow"): Rect {
  const padX = kind === "arrow" ? 300 : 0, padY = kind === "arrow" ? 64 : 0;
  const x = Math.max(0, frame.left, frame.left + (mark.x - padX) * scale);
  const y = Math.max(0, frame.top, frame.top + (mark.y - padY) * scale);
  const right = Math.min(width, frame.right, frame.left + (mark.x + mark.w + padX) * scale);
  const bottom = Math.min(height, frame.bottom, frame.top + (mark.y + mark.h + padY) * scale);
  return { x, y, w: right - x, h: bottom - y };
}

export async function annotationSnapshot(frame: HTMLIFrameElement, mark: Rect, scale: number, kind: "section" | "arrow"): Promise<string> {
  const handler = (window as Window & { webkit?: { messageHandlers?: { lolaAnnotationSnapshot?: {
    postMessage(request: Rect & { viewport: number }): Promise<string>;
  } } } }).webkit?.messageHandlers?.lolaAnnotationSnapshot;
  const crop = annotationCrop(frame.getBoundingClientRect(), mark, scale, innerWidth, innerHeight, kind);
  if (!handler || ![crop.x, crop.y, crop.w, crop.h].every(Number.isFinite) || crop.w <= 0 || crop.h <= 0) throw new Error("Preview capture is unavailable.");
  return handler.postMessage({ ...crop, viewport: innerWidth });
}
