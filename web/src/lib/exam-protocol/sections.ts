import { ExamField, ExamFieldKind } from "@/api/openapi-schema";

import { FIELD_EXAMINER, FIELD_GRADE } from "./draft";

export type SectionID = "basics" | "impression" | "writing";

export type Section = { id: SectionID; fields: ExamField[] };

export const FIELD_QUESTIONS = "questions";

const ORDER: SectionID[] = ["basics", "impression", "writing"];

function sectionOf(f: ExamField): SectionID {
  if (f.id === FIELD_EXAMINER || f.id === FIELD_GRADE) return "basics";
  if (f.kind === ExamFieldKind.text || f.kind === ExamFieldKind.grade) {
    return "basics";
  }
  if (f.kind === ExamFieldKind.multi) return "impression";
  return "writing";
}

export function groupFields(fields: ExamField[]): Section[] {
  const groups = new Map<SectionID, ExamField[]>(ORDER.map((id) => [id, []]));
  for (const f of fields) groups.get(sectionOf(f))?.push(f);

  const writing = groups.get("writing") ?? [];
  groups.set("writing", [
    ...writing.filter((f) => f.id === FIELD_QUESTIONS),
    ...writing.filter((f) => f.id !== FIELD_QUESTIONS),
  ]);

  return ORDER.flatMap((id) => {
    const list = groups.get(id) ?? [];
    return list.length > 0 ? [{ id, fields: list }] : [];
  });
}
