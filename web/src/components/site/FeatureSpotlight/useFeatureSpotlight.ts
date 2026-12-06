"use client";

import { useCallback, useEffect, useState } from "react";

const storageKey = (id: string) => `storyden:feature-spotlight:${id}`;

function hasSeen(id: string) {
  try {
    return window.localStorage.getItem(storageKey(id)) !== null;
  } catch {
    return true;
  }
}

function markSeen(id: string) {
  try {
    window.localStorage.setItem(storageKey(id), new Date().toISOString());
  } catch {}
  window.dispatchEvent(new CustomEvent(SEEN_EVENT, { detail: id }));
}

const SEEN_EVENT = "storyden:feature-spotlight:seen";
const RESET_EVENT = "storyden:feature-spotlight:reset";

export function resetFeatureSpotlight(id: string) {
  try {
    window.localStorage.removeItem(storageKey(id));
  } catch {}
  window.dispatchEvent(new CustomEvent(RESET_EVENT, { detail: id }));
}

export function useFeatureSpotlight(id: string, enabled = true) {
  const [seen, setSeen] = useState(true);

  useEffect(() => {
    setSeen(hasSeen(id));

    function onSeen(event: Event) {
      if ((event as CustomEvent<string>).detail === id) setSeen(true);
    }
    function onReset(event: Event) {
      if ((event as CustomEvent<string>).detail === id) setSeen(false);
    }
    window.addEventListener(SEEN_EVENT, onSeen);
    window.addEventListener(RESET_EVENT, onReset);
    return () => {
      window.removeEventListener(SEEN_EVENT, onSeen);
      window.removeEventListener(RESET_EVENT, onReset);
    };
  }, [id]);

  const dismiss = useCallback(() => {
    markSeen(id);
    setSeen(true);
  }, [id]);

  return { active: enabled && !seen, dismiss };
}
