import assert from "node:assert/strict";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import { CONFIG_FILE, loadConfig } from "./config.js";

describe("loadConfig", () => {
  it("keeps the default view settings a .devx.json doesn't mention", async () => {
    const root = await mkdtemp(path.join(tmpdir(), "devx-config-"));
    try {
      await writeFile(path.join(root, CONFIG_FILE), JSON.stringify({ view: { sort: "name" } }));
      const config = await loadConfig(root);
      assert.deepEqual(config.view, { group: "folder", sort: "name", runningOnly: false, sidebar: true, sidebarWidth: 44, wrap: false, notify: true });
    } finally {
      await rm(root, { recursive: true, force: true });
    }
  });
});
