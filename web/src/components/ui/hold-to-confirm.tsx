"use client";

import {
  KeyboardEvent,
  PointerEvent,
  useCallback,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";

import styles from "./hold-to-confirm.module.css";

type State = "idle" | "holding" | "done";

type Props = {
  label: string;
  holdingLabel: string;
  doneLabel: string;
  hint: string;
  durationMs?: number;
  disabled?: boolean;
  onConfirm: () => void;
};

const DRAIN_SPEED = 4;

export function HoldToConfirmButton({
  label,
  holdingLabel,
  doneLabel,
  hint,
  durationMs = 3000,
  disabled,
  onConfirm,
}: Props) {
  const hintId = useId();
  const buttonRef = useRef<HTMLButtonElement>(null);
  const progressRef = useRef(0);
  const holdingRef = useRef(false);
  const frameRef = useRef<number | null>(null);
  const lastTickRef = useRef<number | null>(null);
  const onConfirmRef = useRef(onConfirm);
  const [state, setState] = useState<State>("idle");

  onConfirmRef.current = onConfirm;

  const paint = (value: number) => {
    buttonRef.current?.style.setProperty("--hold-progress", value.toFixed(4));
  };

  const stopLoop = () => {
    if (frameRef.current !== null) cancelAnimationFrame(frameRef.current);
    frameRef.current = null;
    lastTickRef.current = null;
  };

  const tick = useCallback(
    (now: number) => {
      const last = lastTickRef.current ?? now;
      lastTickRef.current = now;
      const delta = (now - last) / durationMs;

      const next = holdingRef.current
        ? Math.min(1, progressRef.current + delta)
        : Math.max(0, progressRef.current - delta * DRAIN_SPEED);

      progressRef.current = next;
      paint(next);

      if (next >= 1) {
        stopLoop();
        holdingRef.current = false;
        setState("done");
        navigator.vibrate?.(30);
        onConfirmRef.current();
        return;
      }

      if (next <= 0 && !holdingRef.current) {
        stopLoop();
        return;
      }

      frameRef.current = requestAnimationFrame(tick);
    },
    [durationMs],
  );

  const startLoop = () => {
    if (frameRef.current === null) {
      frameRef.current = requestAnimationFrame(tick);
    }
  };

  const press = () => {
    if (disabled || state === "done") return;
    holdingRef.current = true;
    setState("holding");
    startLoop();
  };

  const release = () => {
    if (!holdingRef.current) return;
    holdingRef.current = false;
    setState("idle");
    startLoop();
  };

  useEffect(() => stopLoop, []);

  const wasDisabledRef = useRef(disabled);
  useEffect(() => {
    const wasDisabled = wasDisabledRef.current;
    wasDisabledRef.current = disabled;
    if (wasDisabled && !disabled) {
      progressRef.current = 0;
      paint(0);
      setState("idle");
    }
  }, [disabled]);

  const handlePointerDown = (e: PointerEvent<HTMLButtonElement>) => {
    if (e.button !== 0) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    press();
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLButtonElement>) => {
    if (e.key !== " " && e.key !== "Enter") return;
    e.preventDefault();
    if (!e.repeat) press();
  };

  const handleKeyUp = (e: KeyboardEvent<HTMLButtonElement>) => {
    if (e.key !== " " && e.key !== "Enter") return;
    e.preventDefault();
    release();
  };

  const text =
    state === "done" ? doneLabel : state === "holding" ? holdingLabel : label;

  return (
    <>
      <button
        ref={buttonRef}
        type="button"
        className={styles["button"]}
        data-state={state}
        disabled={disabled}
        aria-describedby={hintId}
        aria-busy={state === "done"}
        onPointerDown={handlePointerDown}
        onPointerUp={release}
        onPointerCancel={release}
        onLostPointerCapture={release}
        onKeyDown={handleKeyDown}
        onKeyUp={handleKeyUp}
        onBlur={release}
        onContextMenu={(e) => e.preventDefault()}
        onClick={(e) => e.preventDefault()}
      >
        <span className={styles["label"]}>{text}</span>
        <span className={styles["fill"]} aria-hidden="true">
          <span className={styles["label"]}>{text}</span>
        </span>
      </button>
      <p id={hintId} className={styles["hint"]}>
        {hint}
      </p>
    </>
  );
}
