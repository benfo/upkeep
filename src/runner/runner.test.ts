import assert from "node:assert/strict";
import { once } from "node:events";
import { createServer } from "node:net";
import { describe, it } from "node:test";
import { script } from "../testing/fixtures.js";
import { Runner } from "./runner.js";

describe("Runner", () => {
  it("records a crash as exited with its code", async () => {
    const runner = new Runner({ watch: false });
    const crash = script("crash", "process.exit(3)");

    const exited = once(runner, "exited");
    await runner.start([crash]);
    await exited;

    assert.deepEqual(runner.state(crash.id), { status: "exited", code: 3 });
  });

  it("records a deliberate stop as stopped, not as a crash", async () => {
    const runner = new Runner({ watch: false });
    const server = script("server", "setInterval(() => {}, 1000)");
    let crashes = 0;
    runner.on("exited", () => crashes++);

    await runner.start([server]);
    assert.deepEqual(runner.state(server.id), { status: "starting" });
    await runner.stopApp(server);

    assert.deepEqual(runner.state(server.id), { status: "stopped" });
    assert.equal(crashes, 0);
  });

  it("leaves an app alone when its port is already taken", async () => {
    const busy = createServer().listen(0, "127.0.0.1");
    await once(busy, "listening");
    const port = (busy.address() as { port: number }).port;

    try {
      const runner = new Runner({ watch: false });
      const app = script("taken", "process.exit(1)", { port });
      let started = false;
      runner.on("starting", () => (started = true));

      await runner.start([app]);

      assert.equal(started, false);
      assert.equal(runner.state(app.id), undefined);
    } finally {
      busy.close();
    }
  });
});
