import {
  ExamAnswer,
  ExamAnswers,
  ExamField,
  ExamProtocol,
  ExamProtocolSaveProps,
} from "@/api/openapi-schema";

export const FIELD_EXAMINER = "examiner";
export const FIELD_GRADE = "grade";

export type Draft = {
  examiner: string;
  answers: ExamAnswers;
  grade?: number;
};

export const emptyDraft: Draft = { examiner: "", answers: {} };

export function draftFromProtocol(p?: ExamProtocol): Draft {
  if (!p) return emptyDraft;
  return { examiner: p.examiner, answers: p.answers ?? {}, grade: p.grade };
}

export function toSaveBody(
  d: Draft,
  baseRevision: number,
): ExamProtocolSaveProps {
  return {
    examiner: d.examiner,
    answers: d.answers,
    grade: d.grade,
    base_revision: baseRevision,
  };
}

export function isAnswerFilled(a?: ExamAnswer) {
  if (!a) return false;
  return (
    (a.values?.length ?? 0) > 0 ||
    (a.other?.trim() ?? "") !== "" ||
    (a.text?.trim() ?? "") !== ""
  );
}

export function isFieldFilled(d: Draft, f: ExamField) {
  if (f.id === FIELD_EXAMINER) return d.examiner.trim() !== "";
  if (f.id === FIELD_GRADE) return d.grade !== undefined;
  return isAnswerFilled(d.answers[f.id]);
}

export function missingFields(d: Draft, fields: ExamField[]) {
  return fields.filter((f) => f.required && !isFieldFilled(d, f));
}

export function fieldLabel(f: ExamField) {
  return f.label.replace(/:$/, "");
}

export function formatAnswer(f: ExamField, p: ExamProtocol) {
  if (f.id === FIELD_EXAMINER) return p.examiner;
  if (f.id === FIELD_GRADE) return p.grade?.toString() ?? "";
  const a = p.answers[f.id];
  if (!a) return "";
  if (a.text !== undefined && (a.values?.length ?? 0) === 0 && !a.other) {
    return a.text;
  }
  return [...(a.values ?? []), a.other?.trim()].filter(Boolean).join(", ");
}

function canonical(d: Draft) {
  const answers = Object.keys(d.answers)
    .sort()
    .flatMap((id) => {
      const a = d.answers[id];
      if (!isAnswerFilled(a)) return [];
      return [
        [
          id,
          [...(a?.values ?? [])].sort(),
          a?.other?.trim() ?? "",
          a?.text?.trim() ?? "",
        ],
      ];
    });
  return JSON.stringify([d.examiner.trim(), d.grade ?? null, answers]);
}

export function isSameDraft(a: Draft, b: Draft) {
  return canonical(a) === canonical(b);
}
