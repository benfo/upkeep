import { EventEmitter } from "node:events";
import { createInterface } from "node:readline";
import { execa } from "execa";
import type { App } from "../types.js";
import { isPortOpen, waitForPort } from "./ports.js";

export type RunnerEvents = {
  starting: [app: App];
  output: [app: App, line: string, stream: "stdout" | "stderr"];
  ready: [app: App, url: string | null];
  /** The port answered before devx started anything, so the app is left alone. */
  alreadyRunning: [app: App];
  exited: [app: App, code: number | null];
};

const URL_IN_OUTPUT = /https?:\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\]):(\d+)/;

const spawnStreaming = (command: string, args: string[], cwd: string, shell = false) =>
  execa(command, args, { cwd, shell, reject: false, buffer: false });

type Child = ReturnType<typeof spawnStreaming>;

type Running = { app: App; process: Child; ready: boolean };

export class Runner extends EventEmitter<RunnerEvents> {
  private readonly running = new Map<string, Running>();
  private readonly startedCompose: App[] = [];
  private stopping = false;

  constructor(private readonly options: { watch: boolean }) {
    super();
  }

  async start(apps: App[]): Promise<void> {
    // Containers usually back the apps (databases, gateways), so they go first.
    const compose = apps.filter((a) => a.kind === "compose");
    const rest = apps.filter((a) => a.kind !== "compose");

    await Promise.all(compose.map((app) => this.startOne(app)));
    await Promise.all(rest.map((app) => this.startOne(app)));
  }

  async stop(): Promise<void> {
    if (this.stopping) return;
    this.stopping = true;

    await Promise.all([...this.running.values()].map(({ process }) => killTree(process)));
    await Promise.all(
      this.startedCompose.map((app) =>
        execa(app.command[0]!, [...composeBase(app), "stop", app.name], { reject: false }),
      ),
    );
  }

  private async startOne(app: App): Promise<void> {
    if (app.port && (await isPortOpen(app.port))) {
      this.emit("alreadyRunning", app);
      return;
    }

    this.emit("starting", app);

    if (app.kind === "compose") {
      const up = await execa(app.command[0]!, app.command.slice(1), { cwd: app.cwd, reject: false, all: true });
      if (up.exitCode !== 0) {
        for (const line of String(up.all ?? "").split("\n")) this.emit("output", app, line, "stderr");
        this.emit("exited", app, up.exitCode ?? null);
        return;
      }
      this.startedCompose.push(app);
      this.track(app, spawnStreaming(app.command[0]!, [...composeBase(app), "logs", "-f", "--no-log-prefix", "--tail", "20", app.name], app.cwd));
      return;
    }

    const command = (this.options.watch && app.watchCommand) || app.command;
    this.track(app, app.kind === "custom"
      ? spawnStreaming(command[0]!, [], app.cwd, true)
      : spawnStreaming(command[0]!, command.slice(1), app.cwd));
  }

  private track(app: App, process: Child): void {
    const entry: Running = { app, process, ready: false };
    this.running.set(app.id, entry);

    const markReady = (url: string | null) => {
      if (entry.ready) return;
      entry.ready = true;
      this.emit("ready", app, url);
    };

    for (const stream of ["stdout", "stderr"] as const) {
      const source = process[stream];
      if (!source) continue;
      createInterface({ input: source }).on("line", (line) => {
        this.emit("output", app, line, stream);
        const match = !app.port && URL_IN_OUTPUT.exec(line);
        if (match) markReady(`http://localhost:${match[1]}`);
      });
    }

    if (app.port) {
      const port = app.port;
      waitForPort(port, () => entry.ready || this.stopping || !this.running.has(app.id))
        .then((open) => open && markReady(`http://localhost:${port}`));
    }

    process.then((result) => {
      this.running.delete(app.id);
      if (!this.stopping) this.emit("exited", app, result.exitCode ?? null);
    });
  }
}

function composeBase(app: App): string[] {
  // command is ["docker", "compose", "-f", <file>, "up", "-d", <service>]
  return app.command.slice(1, 4);
}

/** dotnet run and package-manager scripts spawn children of their own, so the whole tree has to go. */
async function killTree(process: Child): Promise<void> {
  if (process.pid === undefined || process.exitCode !== null) return;
  if (globalThis.process.platform === "win32") {
    await execa("taskkill", ["/pid", String(process.pid), "/T", "/F"], { reject: false });
  } else {
    process.kill("SIGTERM");
  }
  await process.catch(() => undefined);
}
