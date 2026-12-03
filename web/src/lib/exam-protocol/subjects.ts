import { ExamType } from "@/api/openapi-schema";

export function slugify(name: string, fallback: string) {
  const slug = name
    .toLowerCase()
    .replace(/ä/g, "ae")
    .replace(/ö/g, "oe")
    .replace(/ü/g, "ue")
    .replace(/ß/g, "ss")
    .normalize("NFKD")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "")
    .slice(0, 60)
    .replace(/-+$/, "");

  return slug || fallback;
}

export function uniqueID(base: string, taken: Set<string>) {
  let id = base;
  for (let n = 2; taken.has(id); n++) id = `${base}-${n}`;
  taken.add(id);
  return id;
}

export function allSubjects(exams: ExamType[]) {
  const seen = new Set<string>();
  return exams
    .flatMap((e) => e.subjects)
    .filter((s) => !seen.has(s.id) && !!seen.add(s.id));
}
