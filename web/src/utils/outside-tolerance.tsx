import { type ElementType, forwardRef } from "react";

export const OUTSIDE_TOLERANCE_PX = 5;

export type OutsideInteractionEvent = {
  currentTarget: EventTarget | null;
  defaultPrevented: boolean;
  detail: { originalEvent: Event };
  preventDefault(): void;
};

type OutsideHandler = (event: OutsideInteractionEvent) => void;

export function isPointNearElement(
  element: Element,
  x: number,
  y: number,
  tolerance = OUTSIDE_TOLERANCE_PX,
) {
  const rect = element.getBoundingClientRect();
  if (rect.width === 0 || rect.height === 0) return false;

  return (
    x >= rect.left - tolerance &&
    x <= rect.right + tolerance &&
    y >= rect.top - tolerance &&
    y <= rect.bottom + tolerance
  );
}

export function keepOpenNearEdge(handler?: OutsideHandler): OutsideHandler {
  return (event) => {
    handler?.(event);
    if (event.defaultPrevented) return;

    const node = event.currentTarget;
    const original = event.detail?.originalEvent;
    if (!(node instanceof Element) || !(original instanceof MouseEvent)) return;

    if (isPointNearElement(node, original.clientX, original.clientY)) {
      event.preventDefault();
    }
  };
}

export function withOutsideTolerance(Component: ElementType) {
  const Tolerant = forwardRef<unknown, Record<string, unknown>>(
    ({ onPointerDownOutside, ...props }, ref) => (
      <Component
        {...props}
        ref={ref}
        onPointerDownOutside={keepOpenNearEdge(
          onPointerDownOutside as OutsideHandler | undefined,
        )}
      />
    ),
  );
  Tolerant.displayName = "WithOutsideTolerance";
  return Tolerant;
}
