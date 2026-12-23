"use client";

import { PropsWithChildren, useLayoutEffect, useRef } from "react";

import { useTranslation } from "@/lib/i18n";
import { cx } from "@/styled-system/css";
import { styled } from "@/styled-system/jsx";
import type { HTMLStyledProps } from "@/styled-system/types";

import styles from "./skeleton.module.css";

const APPEAR_DELAY_MS = 150;
const HANDOFF_MS = 320;

type BoneProps = HTMLStyledProps<"span"> & {
  shape?: "line" | "text" | "circle" | "pill";
};

export function Bone({ shape = "line", className, ...props }: BoneProps) {
  return (
    <styled.span
      aria-hidden="true"
      data-shape={shape}
      className={cx(styles["bone"], className)}
      h={shape === "text" ? undefined : "3"}
      {...props}
    />
  );
}

export function Words({ children }: PropsWithChildren) {
  return (
    <span aria-hidden="true" className={styles["words"]}>
      {children}
    </span>
  );
}

function prefersReducedMotion() {
  return window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function dissolve(node: HTMLElement) {
  const rect = node.getBoundingClientRect();
  if (rect.width === 0 || rect.height === 0) return;

  const ghost = node.cloneNode(true) as HTMLElement;
  ghost.removeAttribute("role");
  ghost.removeAttribute("aria-busy");
  ghost.removeAttribute("aria-label");
  ghost.setAttribute("aria-hidden", "true");
  ghost.dataset["handoff"] = "leaving";
  ghost.classList.add(styles["ghost"]!);
  ghost.style.top = `${rect.top + window.scrollY}px`;
  ghost.style.left = `${rect.left + window.scrollX}px`;
  ghost.style.width = `${rect.width}px`;
  ghost.style.height = `${rect.height}px`;
  document.body.appendChild(ghost);

  const animation = ghost.animate(
    [
      { opacity: 1, filter: "blur(0)" },
      { opacity: 0, filter: "blur(2px)" },
    ],
    { duration: HANDOFF_MS, easing: "cubic-bezier(0.4, 0, 0.2, 1)" },
  );
  animation.onfinish = () => ghost.remove();
  animation.oncancel = () => ghost.remove();
}

export function SkeletonHandoff({
  children,
  label,
  immediate,
}: PropsWithChildren<{ label?: string; immediate?: boolean }>) {
  const t = useTranslation();
  const ref = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const node = ref.current;
    const mountedAt = performance.now();

    return () => {
      if (!node?.isConnected) return;
      if (performance.now() - mountedAt < APPEAR_DELAY_MS) return;
      if (prefersReducedMotion()) return;
      dissolve(node);
    };
  }, []);

  return (
    <div
      ref={ref}
      className={styles["region"]}
      data-immediate={immediate || undefined}
      role="status"
      aria-busy="true"
      aria-live="polite"
      aria-label={label ?? t.common.loading}
    >
      {children}
    </div>
  );
}
