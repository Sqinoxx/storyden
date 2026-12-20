import { RefObject, useEffect, useRef, useState } from "react";

const DIRECTION_THRESHOLD = 6;

export type HeadroomState = {
  stuck: boolean;
  collapsed: boolean;
};

export function useHeadroom(
  sentinelRef: RefObject<HTMLElement | null>,
  stickyRef: RefObject<HTMLElement | null>,
): HeadroomState {
  const [state, setState] = useState<HeadroomState>({
    stuck: false,
    collapsed: false,
  });
  const stateRef = useRef(state);

  useEffect(() => {
    let lastY = window.scrollY;
    let anchorY = lastY;
    let frame = 0;

    function commit(next: HeadroomState) {
      const prev = stateRef.current;
      if (prev.stuck === next.stuck && prev.collapsed === next.collapsed) {
        return;
      }
      stateRef.current = next;
      setState(next);
    }

    function measure() {
      frame = 0;
      const sentinel = sentinelRef.current;
      const sticky = stickyRef.current;
      if (!sentinel || !sticky) return;

      const stickyTop = parseFloat(getComputedStyle(sticky).top) || 0;
      const stuck = sentinel.getBoundingClientRect().top < stickyTop - 1;
      const y = window.scrollY;

      if (!stuck) {
        anchorY = y;
        lastY = y;
        commit({ stuck: false, collapsed: false });
        return;
      }

      const directionChanged = y > lastY !== anchorY < lastY;
      if (directionChanged) anchorY = lastY;
      lastY = y;

      const travelled = y - anchorY;
      let collapsed = stateRef.current.collapsed;
      if (travelled > DIRECTION_THRESHOLD) collapsed = true;
      else if (travelled < -DIRECTION_THRESHOLD) collapsed = false;

      commit({ stuck: true, collapsed });
    }

    function onScroll() {
      if (!frame) frame = requestAnimationFrame(measure);
    }

    measure();
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll);
    return () => {
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
      if (frame) cancelAnimationFrame(frame);
    };
  }, [sentinelRef, stickyRef]);

  return state;
}
