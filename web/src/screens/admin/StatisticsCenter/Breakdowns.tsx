"use client";

import { useState } from "react";

import type { StatisticsReportBreakdown } from "@/api/openapi-schema";

import styles from "./center.module.css";

import { SubjectName } from "./SubjectName";
import { formatCount, formatShare } from "./format";
import { keyLabel, semesterOrder } from "./labels";

type View = { id: string; label: string; unit: string };
type PanelSpec = {
  title: string;
  note?: string;
  views: View[];
};

const PANELS = {
  devices: {
    title: "Womit und wie?",
    views: [
      { id: "visit:device", label: "Gerät", unit: "Besuche" },
      { id: "visit:browser", label: "Browser", unit: "Besuche" },
      { id: "visit:os", label: "System", unit: "Besuche" },
      { id: "visit:mode", label: "App", unit: "Besuche" },
    ],
  },
  reading: {
    title: "Was wird gelesen?",
    views: [
      { id: "page_view:thread", label: "Themen", unit: "Aufrufe" },
      { id: "page_view:node", label: "Wiki", unit: "Aufrufe" },
      { id: "page_view:category", label: "Kategorien", unit: "Aufrufe" },
      { id: "page_view:route", label: "Bereiche", unit: "Aufrufe" },
    ],
  },
  paths: {
    title: "Wie geht es weiter?",
    note: "Von welchem Bereich aus welcher als Nächstes geöffnet wird.",
    views: [{ id: "page_view:path", label: "Wege", unit: "Aufrufe" }],
  },
  sources: {
    title: "Wie kommen sie her?",
    note: "Besuche ohne erkennbare Herkunft fehlen in der Liste.",
    views: [
      { id: "visit:referrer", label: "Von", unit: "Besuche" },
      { id: "visit:entry", label: "Erste Seite", unit: "Besuche" },
      { id: "outbound:host", label: "Nach außen", unit: "Klicks" },
    ],
  },
  writing: {
    title: "Wo wird geschrieben?",
    views: [
      { id: "reply:category", label: "Antworten", unit: "Antworten" },
      { id: "thread:category", label: "Neue Themen", unit: "Themen" },
    ],
  },
  semesters: {
    title: "Aus welchem Semester?",
    views: [
      { id: "active:semester", label: "Aktive", unit: "pro Tag" },
      { id: "contributor:semester", label: "Schreibende", unit: "pro Tag" },
      { id: "signup:semester", label: "Neue", unit: "Mitglieder" },
    ],
  },
  actions: {
    title: "Was wird moderiert?",
    views: [{ id: "moderation:label", label: "Aktionen", unit: "Aktionen" }],
  },
  logins: {
    title: "Wie melden sie sich an?",
    views: [
      { id: "login_method:label", label: "Erfolgreich", unit: "Anmeldungen" },
      { id: "login_failed:label", label: "Fehlgeschlagen", unit: "Versuche" },
      { id: "login_locked:label", label: "Gesperrt", unit: "Versuche" },
    ],
  },
} satisfies Record<string, PanelSpec>;

type PanelName = keyof typeof PANELS;

export function breakdownsOf(...names: PanelName[]): string[] {
  return names.flatMap((n) => PANELS[n].views.map((v) => v.id));
}

const SHORT = 8;

export function BreakdownPanel({
  name,
  breakdowns,
}: {
  name: PanelName;
  breakdowns: StatisticsReportBreakdown[];
}) {
  const spec: PanelSpec = PANELS[name];
  const [viewID, setViewID] = useState(spec.views[0]!.id);
  const [expanded, setExpanded] = useState(false);
  const view = spec.views.find((v) => v.id === viewID)!;
  const breakdown = breakdowns.find(
    (b) => `${b.metric}:${b.dimension}` === viewID,
  );
  const bySemester = breakdown?.dimension === "semester";

  const items = [...(breakdown?.items ?? [])].filter((i) => i.count > 0);
  if (bySemester) {
    items.sort((a, b) => semesterOrder(a.key) - semesterOrder(b.key));
  }
  const top = Math.max(0, ...items.map((i) => i.count));
  const limit = bySemester ? 14 : SHORT;
  const visible = expanded ? items : items.slice(0, limit);

  return (
    <section className={styles["panel"]}>
      <header className={styles["panelHead"]}>
        <h2>{spec.title}</h2>
        <div className={styles["views"]} hidden={spec.views.length === 1}>
          {spec.views.map((v) => (
            <button
              key={v.id}
              type="button"
              aria-pressed={v.id === viewID}
              onClick={() => {
                setViewID(v.id);
                setExpanded(false);
              }}
            >
              {v.label}
            </button>
          ))}
        </div>
      </header>

      {items.length === 0 ? (
        <p className={styles["empty"]}>
          In diesem Zeitraum gibt es dazu keine Daten.
        </p>
      ) : (
        <ol
          className={styles["bars"]}
          aria-label={`${view.label}, ${view.unit}`}
        >
          {visible.map((item) => {
            const name = item.label ?? keyLabel(breakdown!.dimension, item.key);
            return (
              <li key={item.key}>
                <span className={styles["barName"]} title={name}>
                  <SubjectName
                    kind={breakdown!.dimension}
                    subjectKey={item.key}
                    known={!!item.label}
                    path={item.path}
                  >
                    {name}
                  </SubjectName>
                </span>
                <span className={styles["barValue"]}>
                  {formatCount(item.count)}
                </span>
                <span className={styles["barShare"]}>
                  {formatShare(item.count, breakdown!.total)}
                </span>
                <span className={styles["bar"]} aria-hidden>
                  <i style={{ width: `${(item.count / top) * 100}%` }} />
                </span>
              </li>
            );
          })}
        </ol>
      )}

      {items.length > limit && (
        <button
          type="button"
          className={styles["more"]}
          onClick={() => setExpanded(!expanded)}
        >
          {expanded ? "Weniger anzeigen" : `Alle ${items.length} anzeigen`}
        </button>
      )}
      {spec.note && viewID === spec.views[0]!.id && items.length > 0 && (
        <p className={styles["note"]}>{spec.note}</p>
      )}
    </section>
  );
}
