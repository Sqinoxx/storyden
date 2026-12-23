import type { StatisticsSubjectKind } from "@/api/openapi-schema";

import { Measure, Unit, findMeasure } from "./measures";

export const KIND_LABEL: Record<StatisticsSubjectKind, string> = {
  thread: "Thema",
  category: "Kategorie",
  node: "Wiki-Seite",
  asset: "Datei",
  member: "Mitglied",
};

export const CREATED_LABEL: Record<StatisticsSubjectKind, string> = {
  thread: "Erstellt",
  category: "Angelegt",
  node: "Angelegt",
  asset: "Hochgeladen",
  member: "Dabei seit",
};

export const LAST_LABEL: Record<StatisticsSubjectKind, string> = {
  thread: "Letzte Antwort",
  category: "Letzter Beitrag",
  node: "Zuletzt geändert",
  asset: "",
  member: "Zuletzt da",
};

type Fact = { id: string; label: string; unit?: Unit };

const OPENED: Fact[] = [
  { id: "page_view", label: "Aufrufe insgesamt" },
  { id: "page_reader", label: "Davon Lesende" },
];

export const FACTS: Record<StatisticsSubjectKind, Fact[]> = {
  thread: [
    ...OPENED,
    { id: "replies", label: "Antworten" },
    { id: "participants", label: "Beteiligte" },
    { id: "likes", label: "Likes" },
  ],
  category: [
    ...OPENED,
    { id: "threads", label: "Themen" },
    { id: "replies", label: "Antworten" },
    { id: "unanswered", label: "Ohne Antwort" },
  ],
  node: [
    ...OPENED,
    { id: "versions", label: "Fassungen" },
    { id: "children", label: "Unterseiten" },
  ],
  asset: [
    { id: "file_preview", label: "Vorschauen insgesamt" },
    { id: "file_download", label: "Downloads insgesamt" },
    { id: "bytes", label: "Größe", unit: "bytes" },
  ],
  member: [
    { id: "threads", label: "Themen" },
    { id: "replies", label: "Antworten" },
    { id: "likes", label: "Likes bekommen" },
    { id: "likes_given", label: "Likes vergeben" },
    { id: "uploads", label: "Hochgeladene Dateien" },
    { id: "active_days", label: "Tage mit Besuch" },
  ],
};

function rename(id: string, label: string, hint: string): Measure {
  return { ...findMeasure(id), label, hint };
}

const reader: Measure = {
  id: "page_reader",
  label: "Lesende",
  hint: "Angemeldete Mitglieder, jedes zählt einmal pro Tag.",
  unit: "count",
  metrics: ["page_reader"],
  value: (read) => read("page_reader")?.count,
  higherIsBetter: true,
};

const likes: Measure = {
  id: "like",
  label: "Likes",
  hint: "Likes auf diese Beiträge.",
  unit: "count",
  metrics: ["like"],
  value: (read) => read("like")?.count,
  higherIsBetter: true,
};

const PAGE = ["page_view", "read_time"].map((id) => findMeasure(id));
const reading = [PAGE[0]!, reader, PAGE[1]!];

export const SUBJECT_MEASURES: Record<StatisticsSubjectKind, Measure[]> = {
  thread: [...reading, findMeasure("reply"), likes],
  category: [...reading, findMeasure("thread"), findMeasure("reply")],
  node: reading,
  asset: [findMeasure("file_preview"), findMeasure("file_download")],
  member: [
    {
      id: "active_seconds",
      label: "Zeit im Forum",
      hint: "Wie lange dieses Mitglied das Forum sichtbar offen hatte.",
      unit: "duration",
      metrics: ["active"],
      value: (read) => read("active")?.sum,
      higherIsBetter: true,
    },
    rename(
      "page_view",
      "Seitenaufrufe",
      "Wie viele Seiten geöffnet wurden. Welche, wird nicht gespeichert.",
    ),
    findMeasure("visit"),
    findMeasure("thread"),
    findMeasure("reply"),
    { ...likes, label: "Likes bekommen" },
  ],
};

export const LIST_LABEL: Record<string, { title: string; count?: string }> = {
  files: { title: "Dateien darin", count: "Geöffnet" },
  threads: { title: "Meistgelesene Themen", count: "Aufrufe" },
  used_in: { title: "Hier eingebunden" },
  categories: { title: "Schreibt in", count: "Beiträge" },
};
