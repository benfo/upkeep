import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { Runner } from "../runner/runner.js";
import { app } from "../testing/fixtures.js";
import type { App } from "../types.js";
import { cleanLine, levelOf, LogStore } from "./log-store.js";

describe("levelOf", () => {
  it("reads errors and warnings from the text", () => {
    assert.equal(levelOf("fail: Microsoft.AspNetCore.Server[1] Unhandled exception", false), "error");
    assert.equal(levelOf("warn: retrying connection", false), "warn");
    assert.equal(levelOf("info: Now listening on http://localhost:5010", false), "info");
  });

  it("treats build summaries with zero errors as info", () => {
    assert.equal(levelOf("Build succeeded. 0 Warning(s) 0 Error(s)", false), "info");
  });

  it("only raises plain stderr to a warning, since many tools log everything there", () => {
    assert.equal(levelOf("npm notice New minor version available", true), "warn");
  });
});

describe("cleanLine", () => {
  it("keeps the last state of a progress line rewritten with carriage returns", () => {
    assert.equal(cleanLine("10%\r50%\r100% done\r"), "100% done");
  });

  it("drops cursor movement and title sequences but keeps colours", () => {
    assert.equal(cleanLine("\x1b[2K\x1b[1G\x1b]0;title\x07\x1b[32mok\x1b[0m"), "\x1b[32mok\x1b[0m");
  });

  it("turns tabs into spaces so they can't push text past a pane's edge", () => {
    assert.equal(cleanLine("a\tb"), "a    b");
  });
});

describe("LogStore", () => {
  const api = app("dotnet:Api", "dotnet", "backend/Api/Api.csproj");
  const web = app("node:web", "node", "frontend/web/package.json");

  function storeWith(lines: [App, string][]) {
    const runner = new Runner({ watch: false });
    const store = new LogStore(runner);
    for (const [from, text] of lines) runner.emit("output", from, text, "stdout");
    return { runner, store };
  }

  it("returns only lines at or above the minimum level, from the requested apps", () => {
    const { store } = storeWith([[api, "info: up"], [api, "fail: boom"], [web, "fail: other"]]);
    const { lines, total } = store.tail(new Set([api.id]), "error", 10, 0);
    assert.deepEqual(lines.map((l) => l.text), ["fail: boom"]);
    assert.equal(total, 1);
  });

  it("skips the newest lines by the scroll offset", () => {
    const { store } = storeWith([[api, "one"], [api, "two"], [api, "three"]]);
    assert.deepEqual(store.tail(new Set([api.id]), "info", 2, 1).lines.map((l) => l.text), ["one", "two"]);
  });

  it("counts errors per app and resets the count when the app starts again", () => {
    const { runner, store } = storeWith([[api, "fail: one"], [api, "error: two"]]);
    assert.equal(store.errorCount(api.id), 2);
    runner.emit("starting", api);
    assert.equal(store.errorCount(api.id), 0);
  });
});
