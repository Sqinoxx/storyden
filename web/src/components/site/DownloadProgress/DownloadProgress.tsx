"use client";

import { useEffect, useState, useSyncExternalStore } from "react";

import { useTranslation } from "@/lib/i18n";
import {
  ActiveDownload,
  cancelDownload,
  getDownloads,
  getServerDownloads,
  shareDownload,
  subscribeDownloads,
} from "@/utils/downloads";

import styles from "./DownloadProgress.module.css";

const SHOW_AFTER_MS = 250;
const COLLAPSE_AFTER_MS = 3500;

export function DownloadProgressHost() {
  const downloads = useSyncExternalStore(
    subscribeDownloads,
    getDownloads,
    getServerDownloads,
  );

  if (downloads.length === 0) return null;

  return (
    <div className={styles["stack"]}>
      {downloads.map((download) => (
        <DownloadPill key={download.id} download={download} />
      ))}
    </div>
  );
}

function DownloadPill({ download }: { download: ActiveDownload }) {
  const t = useTranslation();
  const [visible, setVisible] = useState(false);
  const [state, setState] = useState<"peek" | "open" | "closed">("peek");
  const { id, filename, percent, done, cancelled, file } = download;

  useEffect(() => {
    if (done || cancelled) return;
    const timer = setTimeout(() => setVisible(true), SHOW_AFTER_MS);
    return () => clearTimeout(timer);
  }, [done, cancelled]);

  useEffect(() => {
    if (!visible || state !== "peek") return;
    const timer = setTimeout(() => setState("closed"), COLLAPSE_AFTER_MS);
    return () => clearTimeout(timer);
  }, [visible, state]);

  if (!visible) return null;

  const waiting = file !== undefined && !done && !cancelled;
  const value = done || waiting ? 100 : percent;
  const open = waiting || state !== "closed";

  return (
    <div
      className={styles["pill"]}
      data-open={open || undefined}
      data-done={done || undefined}
      data-cancelled={cancelled || undefined}
      data-indeterminate={value === undefined || undefined}
    >
      <div className={styles["details"]}>
        <div className={styles["clip"]}>
          <span className={styles["name"]}>{filename}</span>
          {waiting && (
            <button
              type="button"
              className={styles["save"]}
              onClick={() => void shareDownload(id, file)}
            >
              {t.common.save}
            </button>
          )}
          {!done && (
            <button
              type="button"
              className={styles["cancel"]}
              aria-label={t.common.cancel}
              title={t.common.cancel}
              onClick={() => cancelDownload(id)}
            >
              <svg viewBox="0 0 12 12" aria-hidden>
                <path d="M3 3l6 6M9 3l-6 6" />
              </svg>
            </button>
          )}
        </div>
      </div>

      <div className={styles["disc"]}>
        <svg
          viewBox="0 0 44 44"
          role="progressbar"
          aria-label={`${t.filePreview.downloading} ${filename}`}
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={value}
        >
          <circle className={styles["fill"]} cx="22" cy="22" r="16.25" />
          <circle className={styles["track"]} cx="22" cy="22" r="15" />
          <circle
            className={styles["ring"]}
            cx="22"
            cy="22"
            r="15"
            pathLength={100}
            style={
              value === undefined
                ? undefined
                : { strokeDashoffset: 100 - value }
            }
          />
          {done ? (
            <path
              className={styles["check"]}
              d="M15.5 22.5l4.5 4.5 8.5-9.5"
              pathLength={100}
            />
          ) : (
            <path className={styles["arrow"]} d="M22 15.5v12M17 23l5 5 5-5" />
          )}
        </svg>
        <button
          type="button"
          className={styles["toggle"]}
          aria-label={filename}
          aria-expanded={open}
          onClick={() => setState(open ? "closed" : "open")}
        />
      </div>
    </div>
  );
}
