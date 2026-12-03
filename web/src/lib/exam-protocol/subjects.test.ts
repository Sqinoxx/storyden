import { test } from "uvu";
import * as assert from "uvu/assert";

import { allSubjects, slugify, uniqueID } from "./subjects";

test("slugify transliterates umlauts and falls back", () => {
  assert.is(slugify("Zahnärztliche Prüfung", "x"), "zahnaerztliche-pruefung");
  assert.is(slugify("!!!", "fach"), "fach");
});

test("uniqueID appends a counter for taken ids", () => {
  const taken = new Set(["mkg"]);
  assert.is(uniqueID("mkg", taken), "mkg-2");
  assert.is(uniqueID("mkg", taken), "mkg-3");
  assert.is(uniqueID("kfo", taken), "kfo");
});

test("allSubjects merges exams without duplicates in order", () => {
  const subjects = allSubjects([
    {
      id: "a",
      name: "A",
      title_template: "",
      subjects: [
        { id: "x", name: "X" },
        { id: "y", name: "Y" },
      ],
    },
    {
      id: "b",
      name: "B",
      title_template: "",
      subjects: [
        { id: "y", name: "Y2" },
        { id: "z", name: "Z" },
      ],
    },
  ]);
  assert.equal(
    subjects.map((s) => s.id),
    ["x", "y", "z"],
  );
});

test.run();
