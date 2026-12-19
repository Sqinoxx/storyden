import { describe, expect, it, vi } from "vitest";

import {
  OutsideInteractionEvent,
  isPointNearElement,
  keepOpenNearEdge,
} from "./outside-tolerance";

function elementAt(left: number, top: number, width: number, height: number) {
  const el = document.createElement("div");
  el.getBoundingClientRect = () =>
    ({
      left,
      top,
      width,
      height,
      right: left + width,
      bottom: top + height,
    }) as DOMRect;
  return el;
}

function outsideEvent(
  node: Element,
  clientX: number,
  clientY: number,
): OutsideInteractionEvent {
  const event = {
    currentTarget: node,
    defaultPrevented: false,
    detail: {
      originalEvent: new MouseEvent("pointerdown", { clientX, clientY }),
    },
    preventDefault() {
      event.defaultPrevented = true;
    },
  };
  return event;
}

describe("isPointNearElement", () => {
  const el = elementAt(100, 100, 200, 100);

  it("accepts points up to 5px outside the edge", () => {
    expect(isPointNearElement(el, 95, 150)).toBe(true);
    expect(isPointNearElement(el, 305, 205)).toBe(true);
  });

  it("rejects points further than 5px away", () => {
    expect(isPointNearElement(el, 94, 150)).toBe(false);
    expect(isPointNearElement(el, 200, 206)).toBe(false);
  });

  it("ignores elements without size", () => {
    expect(isPointNearElement(elementAt(0, 0, 0, 0), 0, 0)).toBe(false);
  });
});

describe("keepOpenNearEdge", () => {
  const el = elementAt(100, 100, 200, 100);

  it("keeps the layer open for presses within the tolerance", () => {
    const event = outsideEvent(el, 303, 150);
    keepOpenNearEdge()(event);
    expect(event.defaultPrevented).toBe(true);
  });

  it("lets the layer close for presses far away", () => {
    const event = outsideEvent(el, 400, 150);
    keepOpenNearEdge()(event);
    expect(event.defaultPrevented).toBe(false);
  });

  it("calls the original handler first", () => {
    const handler = vi.fn();
    const event = outsideEvent(el, 400, 150);
    keepOpenNearEdge(handler)(event);
    expect(handler).toHaveBeenCalledWith(event);
  });
});
