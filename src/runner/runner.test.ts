import assert from "node:assert/strict";
import { once } from "node:events";
import { createServer } from "node:net";
import { describe, it } from "node:test";
import { script } from "../testing/fixtures.js";
import type { App } from "../types.js";
import { Runner } from "./runner.js";

async function freePort(): Promise<number> {
  const server = createServer().listen(0, "127.0.0.1");
  await once(server, "listening");
  const { port } = server.address() as { port: number };
  server.close();
  await once(server, "close");
  return port;
}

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

  describe("dependencies", () => {
    const runnerFor = (...apps: App[]) => {
      const byId = new Map(apps.map((a) => [a.id, a]));
      return new Runner({ watch: false, lookup: (id) => byId.get(id) });
    };

    it("starts a dependency that isn't running, and the dependent only once it's ready", async () => {
      const port = await freePort();
      const dependency = script("dep", `require('net').createServer().listen(${port}, '127.0.0.1')`, { port });
      const dependent = script("app", "setInterval(() => {}, 1000)", { dependsOn: ["dep"] });
      const runner = runnerFor(dependency, dependent);
      const events: string[] = [];
      runner.on("starting", (a) => events.push(`starting ${a.id}`));
      runner.on("ready", (a) => events.push(`ready ${a.id}`));

      try {
        await runner.start([dependent]);
        assert.deepEqual(events, ["starting dep", "ready dep", "starting app"]);
      } finally {
        await runner.stop();
      }
    });

    it("doesn't start a dependent whose dependency crashes", async () => {
      const dependent = script("app", "process.exit(0)", { dependsOn: ["dep"] });
      const runner = runnerFor(script("dep", "process.exit(1)"), dependent);

      await runner.start([dependent]);

      assert.deepEqual(runner.state("app"), { status: "blocked", reason: "dep exited (1)" });
    });

    it("doesn't start an app whose dependency devx can't find", async () => {
      const dependent = script("app", "process.exit(0)", { dependsOn: ["missing"] });
      const runner = runnerFor(dependent);

      await runner.start([dependent]);

      assert.deepEqual(runner.state("app"), { status: "blocked", reason: "depends on missing, which devx can't find" });
    });

    it("doesn't start apps that depend on each other", async () => {
      const a = script("a", "process.exit(0)", { dependsOn: ["b"] });
      const b = script("b", "process.exit(0)", { dependsOn: ["a"] });
      const runner = runnerFor(a, b);

      await runner.start([a]);

      assert.equal(runner.state("a")?.status, "blocked");
      assert.equal(runner.state("b")?.status, "blocked");
    });
  });

  it("fills in $PORT in shell commands and sets PORT in the environment", async () => {
    const port = await freePort();
    const runner = new Runner({ watch: false });
    const app = script("echo", "console.log('$PORT', process.env.PORT)", { port });
    const lines: string[] = [];
    runner.on("output", (_, line) => lines.push(line));

    const exited = once(runner, "exited");
    await runner.start([app]);
    await exited;

    assert.deepEqual(lines, [`${port} ${port}`]);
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
