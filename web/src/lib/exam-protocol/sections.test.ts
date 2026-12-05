import { test } from "uvu";
import * as assert from "uvu/assert";

import { ExamField } from "@/api/openapi-schema";

import { groupFields } from "./sections";

function field(id: string, kind: string): ExamField {
  return {
    id,
    label: id,
    kind: kind as ExamField["kind"],
    options: [],
    required: true,
  };
}

const ids = (fields: ExamField[]) => fields.map((f) => f.id);

test("groups the default fields into basics, impression and writing", () => {
  const sections = groupFields([
    field("examiner", "text"),
    field("question_sharing", "multi"),
    field("atmosphere", "multi"),
    field("examiner_quirks", "textarea"),
    field("study_tips", "textarea"),
    field("grade", "grade"),
    field("questions", "textarea"),
  ]);

  assert.equal(
    sections.map((s) => [s.id, ids(s.fields)]),
    [
      ["basics", ["examiner", "grade"]],
      ["impression", ["question_sharing", "atmosphere"]],
      ["writing", ["questions", "examiner_quirks", "study_tips"]],
    ],
  );
});

test("puts unknown kinds into writing", () => {
  const sections = groupFields([
    field("notes", "textarea"),
    field("mystery", "future"),
  ]);
  assert.equal(
    sections.map((s) => [s.id, ids(s.fields)]),
    [["writing", ["notes", "mystery"]]],
  );
});

test("omits empty sections", () => {
  assert.equal(groupFields([]), []);
  assert.equal(
    groupFields([field("atmosphere", "multi")]).map((s) => s.id),
    ["impression"],
  );
});

test.run();
