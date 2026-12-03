import { ExamExport, ExamField, ExamFieldKind } from "@/api/openapi-schema";

export type ExportBlock = {
  label: string;
  hint?: string;
  value: string;
  italic: boolean;
};

export type ExportPage = {
  heading: string;
  subject: string;
  blocks: ExportBlock[];
};

export type ExportModel = {
  title: string;
  footer: string;
  pages: ExportPage[];
};

const italicKinds = new Set<string>([ExamFieldKind.text, ExamFieldKind.multi]);

export function buildExportModel(
  data: ExamExport,
  fields: ExamField[],
): ExportModel {
  const kinds = new Map(fields.map((f) => [f.id, f.kind]));
  const heading = `${data.title.trim()}:`;

  return {
    title: data.title,
    footer: data.footer,
    pages: data.protocols.map((p) => ({
      heading,
      subject: p.subject_name,
      blocks: p.fields
        .filter((f) => f.value.trim() !== "")
        .map((f) => ({
          label: f.label,
          hint: f.hint,
          value: f.value.replace(/\r\n?/g, "\n"),
          italic: italicKinds.has(kinds.get(f.id) ?? ""),
        })),
    })),
  };
}

export function exportFilename(title: string, ext: "pdf" | "docx") {
  const base = title
    .normalize("NFC")
    .replace(/[\\/:*?"<>|]+/g, "")
    .replace(/\s+/g, " ")
    .trim();
  return `${base || "Gedankenprotokolle"}.${ext}`;
}
