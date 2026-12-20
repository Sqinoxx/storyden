import { RefObject, useEffect, useState } from "react";

export function useStuck(stickyRef: RefObject<HTMLElement | null>): boolean {
  const [stuck, setStuck] = useState(false);

  useEffect(() => {
    let frame = 0;

    function measure() {
      frame = 0;
      const sticky = stickyRef.current;
      if (!sticky) return;
      const stickyTop = parseFloat(getComputedStyle(sticky).top) || 0;
      setStuck(
        window.scrollY > 0 &&
          sticky.getBoundingClientRect().top <= stickyTop + 1,
      );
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
  }, [stickyRef]);

  return stuck;
}
