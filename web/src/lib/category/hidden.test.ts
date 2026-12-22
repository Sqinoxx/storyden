import { test } from "uvu";
import * as assert from "uvu/assert";

import { hiddenCategoryIDs } from "./hidden";

test("descendants of a hidden category are hidden too", () => {
  const hidden = hiddenCategoryIDs([
    { id: "books", hidden: true },
    { id: "novels", parent: "books", hidden: false },
    { id: "crime", parent: "novels" },
    { id: "open", hidden: false },
  ]);

  assert.equal([...hidden].sort(), ["books", "crime", "novels"]);
});

test("a hidden child leaves its parent visible", () => {
  const hidden = hiddenCategoryIDs([
    { id: "books" },
    { id: "novels", parent: "books", hidden: true },
  ]);

  assert.equal([...hidden], ["novels"]);
});

test("cyclic parents terminate", () => {
  const hidden = hiddenCategoryIDs([
    { id: "a", parent: "b" },
    { id: "b", parent: "a" },
  ]);

  assert.is(hidden.size, 0);
});

test.run();
