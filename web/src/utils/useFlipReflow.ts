import { RefObject, useLayoutEffect, useRef } from "react";

type Point = { x: number; y: number };

const GLIDE: KeyframeAnimationOptions = {
  duration: 340,
  easing: "cubic-bezier(0.22, 1, 0.36, 1)",
};

const ENTER: KeyframeAnimationOptions = {
  duration: 240,
  delay: 90,
  easing: "cubic-bezier(0.22, 1, 0.36, 1)",
  fill: "backwards",
};

function measure(container: HTMLElement, keys: string[]) {
  const positions = new Map<string, Point>();
  Array.from(container.children).forEach((child, i) => {
    const key = keys[i];
    if (!key || !(child instanceof HTMLElement)) return;
    positions.set(key, { x: child.offsetLeft, y: child.offsetTop });
  });
  return positions;
}

export function useFlipReflow<T extends HTMLElement>(
  ref: RefObject<T | null>,
  keys: string[],
) {
  const previous = useRef<Map<string, Point> | null>(null);
  const keysRef = useRef(keys);
  keysRef.current = keys;
  const signature = keys.join("|");

  useLayoutEffect(() => {
    const container = ref.current;
    if (!container) {
      previous.current = null;
      return;
    }

    const children = Array.from(container.children) as HTMLElement[];
    const next = measure(container, keys);
    const before = previous.current;
    previous.current = next;

    if (!before) return;

    children.forEach((child) =>
      child.getAnimations().forEach((animation) => animation.cancel()),
    );

    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      return;
    }

    const gliding = Array.from(before).some(([key, from]) => {
      const to = next.get(key);
      return (
        !to || Math.abs(from.x - to.x) >= 1 || Math.abs(from.y - to.y) >= 1
      );
    });
    const enter = gliding ? ENTER : { ...ENTER, delay: 0 };

    children.forEach((child, i) => {
      const key = keys[i];
      const to = key && next.get(key);
      if (!to) return;
      const from = before.get(key);

      if (!from) {
        child.animate(
          [
            { opacity: 0, transform: "scale(0.96)" },
            { opacity: 1, transform: "scale(1)" },
          ],
          enter,
        );
        return;
      }

      const dx = from.x - to.x;
      const dy = from.y - to.y;
      if (Math.abs(dx) < 1 && Math.abs(dy) < 1) return;

      child.animate(
        [
          { transform: `translate(${dx}px, ${dy}px)` },
          { transform: "translate(0, 0)" },
        ],
        GLIDE,
      );
    });
  }, [signature]);

  useLayoutEffect(() => {
    const container = ref.current;
    if (!container) return;
    const observer = new ResizeObserver(() => {
      previous.current = measure(container, keysRef.current);
    });
    observer.observe(container);
    return () => observer.disconnect();
  }, [ref, signature]);
}
