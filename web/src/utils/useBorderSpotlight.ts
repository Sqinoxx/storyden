import { RefObject, useEffect } from "react";

export function useBorderSpotlight(
  containerRef: RefObject<HTMLElement | null>,
  mounted: boolean,
) {
  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;
    if (!window.matchMedia("(hover: hover) and (pointer: fine)").matches) {
      return;
    }

    let frame = 0;
    let x = 0;
    let y = 0;

    const paint = () => {
      frame = 0;
      const cards = container.querySelectorAll<HTMLElement>("[data-spotlight]");
      for (const card of cards) {
        const rect = card.getBoundingClientRect();
        card.style.setProperty("--spot-x", `${x - rect.left}px`);
        card.style.setProperty("--spot-y", `${y - rect.top}px`);
      }
    };

    const onMove = (e: PointerEvent) => {
      if (e.pointerType !== "mouse") return;
      x = e.clientX;
      y = e.clientY;
      container.dataset["spotlightActive"] = "";
      if (!frame) frame = requestAnimationFrame(paint);
    };

    const onLeave = () => {
      delete container.dataset["spotlightActive"];
    };

    container.addEventListener("pointermove", onMove);
    container.addEventListener("pointerleave", onLeave);
    return () => {
      container.removeEventListener("pointermove", onMove);
      container.removeEventListener("pointerleave", onLeave);
      if (frame) cancelAnimationFrame(frame);
    };
  }, [containerRef, mounted]);
}
