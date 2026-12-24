import { PointerEvent, useEffect, useRef } from "react";

const INTENT_DELAY_MS = 65;

export function useHoverIntent(onIntent: () => void) {
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);

  function cancel() {
    clearTimeout(timer.current);
  }

  useEffect(() => cancel, []);

  return {
    onPointerEnter: (event: PointerEvent) => {
      if (event.pointerType === "touch") return;
      cancel();
      timer.current = setTimeout(onIntent, INTENT_DELAY_MS);
    },
    onPointerLeave: cancel,
  };
}
