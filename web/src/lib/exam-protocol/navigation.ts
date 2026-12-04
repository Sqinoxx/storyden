import { ExamSubject, ExamSubjectStatus } from "@/api/openapi-schema";

const pending: ExamSubjectStatus[] = ["open", "draft"];

export function nextPendingSubject(
  subjects: ExamSubject[],
  statuses: Map<string, ExamSubjectStatus>,
  currentID: string,
): ExamSubject | undefined {
  const start = subjects.findIndex((s) => s.id === currentID);
  for (let i = 1; i < subjects.length; i++) {
    const s = subjects[(start + i) % subjects.length];
    if (
      s &&
      s.id !== currentID &&
      pending.includes(statuses.get(s.id) ?? "open")
    ) {
      return s;
    }
  }
  return undefined;
}
