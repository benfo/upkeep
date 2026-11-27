import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { LogLine } from "./log-store.js";
import { findMatches, matchAtOrBefore, nextMatch, splitOnMatches } from "./log-search.js";

const line = (text: string): LogLine => ({ appId: "a", text, event: false, level: "info" });

describe("findMatches", () => {
  it("matches visible text regardless of case and colour codes", () => {
    const lines = [line("Timeout calling RS"), line("ok"), line("\x1b[31mtime\x1b[0mout again")];
    assert.deepEqual(findMatches(lines, "TIMEOUT"), [0, 2]);
  });
});

describe("nextMatch", () => {
  const matches = [2, 5, 9];

  it("steps to the closest older or newer match", () => {
    assert.equal(nextMatch(matches, 5, false), 2);
    assert.equal(nextMatch(matches, 5, true), 9);
  });

  it("wraps around at either end", () => {
    assert.equal(nextMatch(matches, 2, false), 9);
    assert.equal(nextMatch(matches, 9, true), 2);
  });
});

describe("matchAtOrBefore", () => {
  it("starts from the cursor's line, or the newest match when none is older", () => {
    assert.equal(matchAtOrBefore([2, 5, 9], 5), 5);
    assert.equal(matchAtOrBefore([2, 5, 9], 1), 9);
    assert.equal(matchAtOrBefore([], 1), null);
  });
});

describe("splitOnMatches", () => {
  it("splits every occurrence out for highlighting", () => {
    assert.deepEqual(splitOnMatches("a Foo b foo", "foo"), [
      { text: "a ", match: false },
      { text: "Foo", match: true },
      { text: " b ", match: false },
      { text: "foo", match: true },
    ]);
  });
});
