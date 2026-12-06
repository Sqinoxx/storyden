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

export function useFeatureSpotlight(id: string, enabled = true) {
  const [seen, setSeen] = useState(true);

  useEffect(() => {
    setSeen(hasSeen(id));

    function onSeen(event: Event) {
      if ((event as CustomEvent<string>).detail === id) setSeen(true);
    }
    window.addEventListener(SEEN_EVENT, onSeen);
    return () => window.removeEventListener(SEEN_EVENT, onSeen);
  }, [id]);

  const dismiss = useCallback(() => {
    markSeen(id);
    setSeen(true);
  }, [id]);

  return { active: enabled && !seen, dismiss };
}
