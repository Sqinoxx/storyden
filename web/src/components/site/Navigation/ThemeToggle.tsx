"use client";

import { Moon, Sun } from "lucide-react";

import { useTheme } from "@/lib/theme/ThemeProvider";
import { css } from "@/styled-system/css";

export function ThemeToggle() {
  const { resolvedTheme, toggleTheme } = useTheme();
  const isDark = resolvedTheme === "dark";

  const label = isDark
    ? "Zum hellen Design wechseln"
    : "Zum dunklen Design wechseln";

  return (
    <button
      type="button"
      onClick={(e) => toggleTheme(e.currentTarget)}
      aria-label={label}
      title={label}
      className={css({
        position: "relative",
        display: "flex",
        alignItems: "center",
        justifyContent: "center",
        w: "9",
        h: "9",
        flexShrink: "0",
        borderRadius: "md",
        border: "none",
        cursor: "pointer",
        color: "fg.muted",
        background: "transparent",
        _hover: {
          background: "bg.subtle",
          color: "fg.default",
        },
        _active: {
          background: "bg.muted",
          transform: "scale(0.97)",
        },
      })}
      style={{
        transition:
          "background 0.2s, color 0.2s, transform var(--durations-faster) var(--easings-default)",
      }}
    >
      {/* Moon icon – visible in dark mode */}
      <span
        aria-hidden="true"
        style={{
          display: "block",
          position: "absolute",
          transition:
            "opacity 0.25s var(--easings-default), transform var(--durations-slower) var(--easings-bounce)",
          opacity: isDark ? 1 : 0,
          transform: isDark ? "rotate(0deg) scale(1)" : "rotate(90deg) scale(0.7)",
          pointerEvents: "none",
        }}
      >
        <Moon size={18} />
      </span>

      {/* Sun icon – visible in light mode */}
      <span
        aria-hidden="true"
        style={{
          display: "block",
          position: "absolute",
          transition:
            "opacity 0.25s var(--easings-default), transform var(--durations-slower) var(--easings-bounce)",
          opacity: isDark ? 0 : 1,
          transform: isDark ? "rotate(-90deg) scale(0.7)" : "rotate(0deg) scale(1)",
          pointerEvents: "none",
        }}
      >
        <Sun size={18} />
      </span>
    </button>
  );
}
