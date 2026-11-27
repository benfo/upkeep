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
  stopped: [app: App];
};

/** Only apps devx has started this session have a state. */
export type AppState =
  | { status: "starting" }
  | { status: "ready"; url: string | null }
  | { status: "exited"; code: number | null }
  | { status: "stopped" };

export const isActive = (state: AppState | undefined) =>
  state?.status === "starting" || state?.status === "ready";

const URL_IN_OUTPUT = /https?:\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\]):(\d+)/;

const spawnStreaming = (command: string, args: string[], cwd: string, shell = false) =>
  execa(command, args, { cwd, shell, reject: false, buffer: false });

type Child = ReturnType<typeof spawnStreaming>;

type Running = { app: App; process: Child; ready: boolean };

export class Runner extends EventEmitter<RunnerEvents> {
  private readonly running = new Map<string, Running>();
  private readonly states = new Map<string, AppState>();
  private readonly startedCompose = new Map<string, App>();
  /** Apps being stopped on purpose, so their exit isn't reported as a crash. */
  private readonly stoppingIds = new Set<string>();
  private stopping = false;

  constructor(private readonly options: { watch: boolean }) {
    super();
  }

  state(id: string): AppState | undefined {
    return this.states.get(id);
  }

  async start(apps: App[]): Promise<void> {
    // Claimed up front so a second batch can't start an app still queued behind this batch's containers.
    const fresh = apps.filter((a) => !isActive(this.states.get(a.id)));
    for (const app of fresh) this.states.set(app.id, { status: "starting" });

    // Containers usually back the apps (databases, gateways), so they go first.
    const compose = fresh.filter((a) => a.kind === "compose");
    const rest = fresh.filter((a) => a.kind !== "compose");

    await Promise.all(compose.map((app) => this.startOne(app)));
    await Promise.all(rest.map((app) => this.startOne(app)));
  }

  async stopApp(app: App): Promise<void> {
    this.stoppingIds.add(app.id);
    const entry = this.running.get(app.id);
    if (entry) await killTree(entry.process);
    if (this.startedCompose.delete(app.id)) {
      await execa(app.command[0]!, [...composeBase(app), "stop", app.name], { reject: false });
    }
    this.stoppingIds.delete(app.id);

    this.states.set(app.id, { status: "stopped" });
    this.emit("stopped", app);
  }

  async stop(): Promise<void> {
    if (this.stopping) return;
    this.stopping = true;

    await Promise.all([...this.running.values()].map(({ process }) => killTree(process)));
    await Promise.all(
      [...this.startedCompose.values()].map((app) =>
        execa(app.command[0]!, [...composeBase(app), "stop", app.name], { reject: false }),
      ),
    );
  }

  private async startOne(app: App): Promise<void> {
    if (app.port && (await isPortOpen(app.port))) {
      this.states.delete(app.id);
      this.emit("alreadyRunning", app);
      return;
    }

    this.emit("starting", app);

    if (app.kind === "compose") {
      const up = await execa(app.command[0]!, app.command.slice(1), { cwd: app.cwd, reject: false, all: true });
      if (up.exitCode !== 0) {
        for (const line of String(up.all ?? "").split("\n")) this.emit("output", app, line, "stderr");
        this.exited(app, up.exitCode ?? null);
        return;
      }
      this.startedCompose.set(app.id, app);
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
    const gone = () => this.stopping || this.running.get(app.id) !== entry;

    const markReady = (url: string | null) => {
      if (entry.ready || gone()) return;
      entry.ready = true;
      this.states.set(app.id, { status: "ready", url });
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
      waitForPort(port, () => entry.ready || gone())
        .then((open) => open && markReady(`http://localhost:${port}`));
    }

    process.then((result) => {
      if (this.running.get(app.id) === entry) this.running.delete(app.id);
      if (!this.stopping && !this.stoppingIds.has(app.id)) this.exited(app, result.exitCode ?? null);
    });
  }

  private exited(app: App, code: number | null): void {
    this.states.set(app.id, { status: "exited", code });
    this.emit("exited", app, code);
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
