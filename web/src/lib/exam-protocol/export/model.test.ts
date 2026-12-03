import { test } from "uvu";
import * as assert from "uvu/assert";

import type { ExamExport, ExamField } from "@/api/openapi-schema";

import { buildExportModel, exportFilename } from "./model";

const fields: ExamField[] = [
  {
    id: "examiner",
    label: "Prüfer:",
    kind: "text",
    options: [],
    required: true,
  },
  {
    id: "grading",
    label: "Die Benotung ist:",
    kind: "multi",
    options: ["Gerecht"],
    required: true,
  },
  {
    id: "study_tips",
    label: "Lerntipp:",
    hint: "(Literatur, Skripte etc.)",
    kind: "textarea",
    options: [],
    required: false,
  },
  { id: "grade", label: "Note:", kind: "grade", options: [], required: true },
];

const data: ExamExport = {
  title: "Fragensammlung zum Physikum Herbst 2024",
  footer: "FS Zahnmedizin Regensburg 2024",
  generated_at: "2024-10-01T00:00:00Z",
  protocols: [
    {
      subject_id: "zahnersatzkunde",
      subject_name: "Zahnersatzkunde",
      fields: [
        { id: "examiner", label: "Prüfer:", value: "Aine Lennon" },
        {
          id: "grading",
          label: "Die Benotung ist:",
          value: "Gerecht, Großzügig",
        },
        {
          id: "study_tips",
          label: "Lerntipp:",
          hint: "(Literatur, Skripte etc.)",
          value: "Vorlesungen\r\nBFE",
        },
        { id: "grade", label: "Note:", value: "1" },
        { id: "general_advice", label: "Allgemeine Ratschläge:", value: "  " },
      ],
    },
  ],
};

test("builds one page per protocol with heading and subject", () => {
  const m = buildExportModel(data, fields);
  assert.is(m.pages.length, 1);
  assert.is(m.pages[0]!.heading, "Fragensammlung zum Physikum Herbst 2024:");
  assert.is(m.pages[0]!.subject, "Zahnersatzkunde");
  assert.is(m.footer, "FS Zahnmedizin Regensburg 2024");
});

test("italicises choice and examiner values but not free text", () => {
  const blocks = buildExportModel(data, fields).pages[0]!.blocks;
  const italic = Object.fromEntries(blocks.map((b) => [b.label, b.italic]));
  assert.equal(italic, {
    "Prüfer:": true,
    "Die Benotung ist:": true,
    "Lerntipp:": false,
    "Note:": false,
  });
});

test("drops empty fields and normalises line breaks", () => {
  const blocks = buildExportModel(data, fields).pages[0]!.blocks;
  assert.is(blocks.length, 4);
  assert.is(blocks[2]!.value, "Vorlesungen\nBFE");
  assert.is(blocks[2]!.hint, "(Literatur, Skripte etc.)");
});

test("exportFilename strips unsafe characters", () => {
  assert.is(
    exportFilename("Physikum: Herbst/2024", "pdf"),
    "Physikum Herbst2024.pdf",
  );
  assert.is(exportFilename("  ", "docx"), "Gedankenprotokolle.docx");
});

test.run();
