import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { LogLine } from "./log-store.js";
import { plainText } from "./log-export.js";

describe("plainText", () => {
  const lines: LogLine[] = [
    { appId: "dotnet:Api", text: "\x1b[31mfail:\x1b[0m boom", event: false, level: "error" },
    { appId: "node:web", text: "ready", event: false, level: "info" },
  ];
  const nameOf = (id: string) => id.slice(id.indexOf(":") + 1);

  it("drops colour codes so pasted text is clean", () => {
    assert.equal(plainText(lines.slice(0, 1), false, nameOf), "fail: boom");
  });

  it("tags each line with its app when several apps are in view", () => {
    assert.equal(plainText(lines, true, nameOf), "[Api] fail: boom\n[web] ready");
  });
});
