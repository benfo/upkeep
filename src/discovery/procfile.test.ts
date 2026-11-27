import assert from "node:assert/strict";
import { mkdir, mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import { discoverProcfile, parseProcfile } from "./procfile.js";

describe("parseProcfile", () => {
  it("reads name: command lines and skips comments and blanks", () => {
    const text = "# services\nweb: uv run uvicorn app.main:app --port 8000\r\n\nworker:   uv run python -m app.worker  \n";
    assert.deepEqual(parseProcfile(text), [
      { name: "web", command: "uv run uvicorn app.main:app --port 8000" },
      { name: "worker", command: "uv run python -m app.worker" },
    ]);
  });
});

describe("discoverProcfile", () => {
  it("names services by folder and variant, and finds or assigns their ports", async () => {
    const root = await mkdtemp(path.join(tmpdir(), "devx-procfile-"));
    try {
      await mkdir(path.join(root, "services/api"), { recursive: true });
      await writeFile(path.join(root, "Procfile"), "web: uv run uvicorn main:app --port 8000\n");
      await writeFile(path.join(root, "services/api/Procfile.dev"), "api: uv run uvicorn main:app --port $PORT\nworker: uv run worker\n");

      const apps = await discoverProcfile(root, ["Procfile", "services/api/Procfile.dev", "services/api/main.py"]);

      assert.deepEqual(
        apps.map((a) => [a.id, a.port]),
        [
          ["procfile:web", 8000],
          ["procfile:services/api:Procfile.dev:api", 5000],
          ["procfile:services/api:Procfile.dev:worker", null],
        ],
      );
    } finally {
      await rm(root, { recursive: true, force: true });
    }
  });
});
