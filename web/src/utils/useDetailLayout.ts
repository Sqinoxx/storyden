import { RefObject, useLayoutEffect, useRef } from "react";

export const DETAIL_EASING = [0.22, 1, 0.36, 1] as const;
export const DETAIL_DURATION_MS = 340;

const CONTAINER_ID = "navigation__container";
const ATTRIBUTE = "data-detail-open";
const ANIMATION_ID = "detail-glide";

function inViewport(rect: DOMRect) {
  return rect.bottom > 0 && rect.top < window.innerHeight;
}

export function useDetailLayout(
  rootRef: RefObject<HTMLElement | null>,
  open: boolean | undefined,
  anchor: string | null,
) {
  const applied = useRef<boolean | undefined>(undefined);
  const lastAnchor = useRef(anchor);
  if (anchor) lastAnchor.current = anchor;

  useLayoutEffect(() => {
    const container = document.getElementById(CONTAINER_ID);
    if (!container || open === undefined || applied.current === open) return;

    const initial = applied.current === undefined;
    applied.current = open;

    if (initial || !rootRef.current) {
      container.toggleAttribute(ATTRIBUTE, open);
      return;
    }

    const items = Array.from(
      rootRef.current.querySelectorAll<HTMLElement>("[data-glide]"),
      (element) => ({
        element,
        key: element.dataset["glide"],
        from: element.getBoundingClientRect(),
      }),
    );
    const visible = items.filter((i) => i.key && inViewport(i.from));
    const anchored =
      visible.find((i) => i.key === lastAnchor.current) ?? visible[0];

    items.forEach(({ element }) =>
      element
        .getAnimations()
        .filter((a) => a.id === ANIMATION_ID)
        .forEach((a) => a.cancel()),
    );

    container.toggleAttribute(ATTRIBUTE, open);

    if (anchored) {
      const shift =
        anchored.element.getBoundingClientRect().top - anchored.from.top;
      window.scrollBy({ top: shift, behavior: "instant" });
    }

    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    items
      .map((item) => ({ ...item, to: item.element.getBoundingClientRect() }))
      .filter(({ from, to }) => inViewport(from) || inViewport(to))
      .forEach(({ element, key, from, to }) => {
        const scale = key && to.width ? from.width / to.width : 1;
        element.animate(
          [
            {
              transformOrigin: "0 0",
              transform: `translate(${from.left - to.left}px, ${from.top - to.top}px) scale(${scale})`,
            },
            { transformOrigin: "0 0", transform: "none" },
          ],
          {
            id: ANIMATION_ID,
            duration: DETAIL_DURATION_MS,
            easing: `cubic-bezier(${DETAIL_EASING.join(", ")})`,
          },
        );
      });
  }, [open, rootRef]);

  useLayoutEffect(
    () => () => {
      applied.current = undefined;
      document.getElementById(CONTAINER_ID)?.removeAttribute(ATTRIBUTE);
    },
    [],
  );
}
