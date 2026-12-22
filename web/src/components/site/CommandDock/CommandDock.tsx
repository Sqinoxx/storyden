"use client";

import {
  JSX,
  PropsWithChildren,
  SyntheticEvent,
  startTransition,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import { Box, Flex } from "@/styled-system/jsx";
import { useClickAway } from "@/utils/useClickAway";

import styles from "./CommandDock.module.css";

const REVEAL: KeyframeAnimationOptions = {
  duration: 220,
  easing: "cubic-bezier(0.2, 0.8, 0.2, 1)",
};

export type Props = {
  isOpen: boolean;
  render: () => JSX.Element;
  onClickOutside?: () => void;
};

export function CommandDock({
  isOpen,
  render,
  onClickOutside,
  children,
}: PropsWithChildren<Props>) {
  const ref = useClickAway<HTMLDivElement>(() => {
    onClickOutside?.();
  });
  const [isMounted, setMounted] = useState(isOpen);

  useEffect(() => {
    if (isOpen) setMounted(true);
  }, [isOpen]);

  const surfaceRef = useRef<HTMLDivElement>(null);
  const panelRef = useRef<HTMLDivElement>(null);

  useLayoutEffect(() => {
    const surface = surfaceRef.current;
    const panel = panelRef.current;
    if (!isOpen || !surface || !panel) return;
    if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;

    const full = surface.getBoundingClientRect();
    if (full.height === 0) return;
    const collapsedHeight = full.bottom - panel.offsetHeight - full.top;
    const animation = surface.animate(
      [
        { transform: `scaleY(${collapsedHeight / full.height})` },
        { transform: "scaleY(1)" },
      ],
      REVEAL,
    );
    return () => animation.cancel();
  }, [isOpen]);

  function prewarm(event: SyntheticEvent) {
    if (isMounted) return;
    if ((event.target as Element).closest("[data-scope='menu']")) return;
    startTransition(() => setMounted(true));
  }

  return (
    <Box
      id="command-dock__overlay"
      className={styles["overlay"]}
      position="fixed"
      left="0"
      bottom="safeBottom"
      width="screen"
      pointerEvents="none"
      zIndex="overlay"
    >
      <Flex
        id="command-dock__outer-container"
        px="2"
        pt="2"
        pb="10"
        justifyContent="end"
        alignItems="center"
        flexDir="column"
      >
        <Flex
          id="command-dock__content-container"
          ref={ref}
          className={`${styles["container"]} ${styles["content"]}`}
          width="full"
          maxW="96"
          minH="0"
          flexDirection="column"
          justifyContent="space-between"
          alignItems="center"
          gap="2"
          p="2"
          pointerEvents="auto"
          onPointerDown={prewarm}
          onFocus={prewarm}
        >
          <div ref={surfaceRef} className={styles["surface"]} aria-hidden />

          {(isOpen || isMounted) && (
            <div
              ref={panelRef}
              className={styles["panel"]}
              data-open={isOpen}
            >
              {render()}
            </div>
          )}

          {children}
        </Flex>
      </Flex>
    </Box>
  );
}
