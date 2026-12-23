"use client";

import { Moon, Sun } from "lucide-react";

import { useTheme } from "@/lib/theme/ThemeProvider";

import styles from "./center.module.css";

export function ThemeSwitch() {
  const { resolvedTheme, toggleTheme } = useTheme();
  const dark = resolvedTheme === "dark";
  const label = dark
    ? "Zum hellen Design wechseln"
    : "Zum dunklen Design wechseln";

  return (
    <button
      type="button"
      className={styles["theme"]}
      aria-label={label}
      title={label}
      onClick={(e) => toggleTheme(e.currentTarget)}
    >
      {dark ? <Sun size={18} aria-hidden /> : <Moon size={18} aria-hidden />}
    </button>
  );
}
