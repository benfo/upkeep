import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { FOOTER, HELP } from "./widgets.js";

// An 80x24 terminal: the footer takes one row and the help pane's border two, leaving 21 rows;
// the border and padding take 3 of the 80 columns.
const ROWS = 24 - 1 - 2;
const COLUMNS = 80 - 3;

describe("help", () => {
  it("fits an 80x24 terminal with its closing hint", () => {
    const rows = HELP.reduce((n, h) => n + h.keys.length, 0) + 1;
    assert.ok(rows <= ROWS, `${rows} rows`);

    const sectionWidth = Math.max(...HELP.map((h) => h.section.length)) + 2;
    const keyWidth = Math.max(...HELP.flatMap((h) => h.keys.map(([k]) => k.length))) + 2;
    for (const [keys, what] of HELP.flatMap((h) => h.keys)) {
      assert.ok(sectionWidth + keyWidth + what.length <= COLUMNS, `"${keys}" row is too wide`);
    }
  });

  it("lists each key once", () => {
    const keys = HELP.flatMap((h) => h.keys.map(([k]) => k));
    assert.equal(new Set(keys).size, keys.length);
  });
});

describe("footer", () => {
  it("fits 80 columns", () => {
    assert.ok(FOOTER.length <= 80, `${FOOTER.length} columns`);
  });
});
