import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { fitToHeight, lineAtRow, rowsOf } from "./log-rows.js";

describe("rowsOf", () => {
  it("counts wrapped rows by visible width, ignoring colour codes", () => {
    assert.equal(rowsOf("x".repeat(25), 10), 3);
    assert.equal(rowsOf(`\x1b[31m${"x".repeat(10)}\x1b[0m`, 10), 1);
  });
});

describe("fitToHeight", () => {
  const rows = (s: string) => rowsOf(s, 10);

  it("keeps the newest lines that fit, dropping older ones", () => {
    const fitted = fitToHeight(["old", "x".repeat(25), "new"], rows, 4);
    assert.deepEqual(fitted.lines, ["x".repeat(25), "new"]);
    assert.deepEqual(fitted.rows, [3, 1]);
  });

  it("still shows a line taller than the pane", () => {
    assert.deepEqual(fitToHeight(["x".repeat(100)], rows, 4).lines, ["x".repeat(100)]);
  });
});

describe("lineAtRow", () => {
  it("maps a row inside a wrapped line to that line", () => {
    assert.equal(lineAtRow([1, 3, 1], 0), 0);
    assert.equal(lineAtRow([1, 3, 1], 3), 1);
    assert.equal(lineAtRow([1, 3, 1], 4), 2);
    assert.equal(lineAtRow([1, 3, 1], 5), null);
  });
});
