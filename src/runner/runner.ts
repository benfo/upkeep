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
  /** Not started because a dependency failed, never became ready, or can't be found. */
  blocked: [app: App, reason: string];
  /** A crashed app set to restart will start again after `delayMs`; `attempt` counts crashes in a row. */
  restarting: [app: App, attempt: number, delayMs: number];
  /** A crashed app set to restart crashed too often in a row, so it's left exited. */
  gaveUp: [app: App, crashes: number];
};

/** Only apps devx has started this session have a state. */
export type AppState =
  | { status: "starting" }
  | { status: "ready"; url: string | null }
  | { status: "exited"; code: number | null }
  | { status: "stopped" }
  | { status: "blocked"; reason: string };

export type RunnerOptions = {
  watch: boolean;
  /** Finds the apps named in `dependsOn`. Without it, dependencies are ignored. */
  lookup?: (id: string) => App | undefined;
  /** How long to wait for a dependency to become ready before giving up on its dependents. */
  readyTimeoutMs?: number;
  restart?: Partial<RestartPolicy>;
};

export type RestartPolicy = {
  /** Wait before the first restart; each crash in a row doubles it, up to `maxDelayMs`. */
  firstDelayMs: number;
  maxDelayMs: number;
  /** Crashes in a row before giving up. */
  attempts: number;
  /** A run at least this long wasn't a crash loop, so the count starts over. */
  stableMs: number;
};

const READY_TIMEOUT_MS = 120_000;
const RESTART_POLICY: RestartPolicy = { firstDelayMs: 1000, maxDelayMs: 30_000, attempts: 5, stableMs: 60_000 };

export const isActive = (state: AppState | undefined) =>
  state?.status === "starting" || state?.status === "ready";

const URL_IN_OUTPUT = /https?:\/\/(?:localhost|127\.0\.0\.1|0\.0\.0\.0|\[::1?\]):(\d+)/;

/** Kinds whose command is one line of shell, as written in a Procfile or .devx.json. */
const SHELL_KINDS = new Set<App["kind"]>(["procfile", "custom"]);

/**
 * Fills in $PORT and ${PORT} before the shell sees the line, because cmd.exe on Windows only expands %PORT%.
 * PORT is set in the environment as well, for programs that read it themselves.
 */
const withPort = (line: string, port: number | null) =>
  port === null ? line : line.replace(/\$\{?PORT\}?/g, String(port));

const spawnStreaming = (command: string, args: string[], cwd: string, shell = false, port: number | null = null) =>
  execa(command, args, {
    cwd,
    shell,
    reject: false,
    buffer: false,
    ...(port !== null && { env: { PORT: String(port) } }),
  });

type Child = ReturnType<typeof spawnStreaming>;

type Running = { app: App; process: Child; ready: boolean; startedAt: number };

export class Runner extends EventEmitter<RunnerEvents> {
  private readonly running = new Map<string, Running>();
  private readonly states = new Map<string, AppState>();
  private readonly startedCompose = new Map<string, App>();
  /** Apps being stopped on purpose, so their exit isn't reported as a crash. */
  private readonly stoppingIds = new Set<string>();
  /** Crashes in a row per app set to restart, and the timer for the restart that's waiting. */
  private readonly crashes = new Map<string, number>();
  private readonly restartTimers = new Map<string, NodeJS.Timeout>();
  private readonly restartPolicy: RestartPolicy;
  /** Auto-restart turned on or off this session, overriding the app's own setting from .devx.json. */
  private readonly restartChoices = new Map<string, boolean>();
  /** Watch mode turned on or off this session, overriding --watch and the app's own setting from .devx.json. */
  private readonly watchChoices = new Map<string, boolean>();
  /** Ports apps announced in their output, kept across restarts so the list can show them while they start. */
  private readonly announcedPorts = new Map<string, number>();
  private stopping = false;

  constructor(private readonly options: RunnerOptions) {
    super();
    this.restartPolicy = { ...RESTART_POLICY, ...options.restart };
  }

  /** The app's known port, or the one it last announced in its output, as Node dev servers do. */
  portOf(app: App): number | null {
    return app.port ?? this.announcedPorts.get(app.id) ?? null;
  }

  /** Whether the app starts again after a crash. */
  restarts(app: App): boolean {
    return this.restartChoices.get(app.id) ?? app.restart ?? false;
  }

  /** Turns auto-restart on or off; turning it off also cancels a restart that's waiting. */
  setRestart(app: App, on: boolean): void {
    this.restartChoices.set(app.id, on);
    if (!on) {
      this.cancelRestart(app.id);
      this.crashes.delete(app.id);
    }
  }

  /** Whether the app runs under its watch command, such as dotnet watch; only apps that have one can. */
  watches(app: App): boolean {
    if (!app.watchCommand) return false;
    return this.watchChoices.get(app.id) ?? (this.options.watch || (app.watch ?? false));
  }

  /** Turns watch mode on or off; it takes effect the next time the app starts. */
  setWatch(app: App, on: boolean): void {
    this.watchChoices.set(app.id, on);
  }

  /** Whether a crashed app is waiting to be started again. */
  restartPending(id: string): boolean {
    return this.restartTimers.has(id);
  }

  private cancelRestart(id: string): void {
    clearTimeout(this.restartTimers.get(id));
    this.restartTimers.delete(id);
  }

  state(id: string): AppState | undefined {
    return this.states.get(id);
  }

  /** Starts the apps and anything they depend on, each app once its dependencies are ready. A start by hand resets the crash count. */
  async start(apps: App[]): Promise<void> {
    for (const app of apps) this.crashes.delete(app.id);
    return this.launch(apps);
  }

  private async launch(apps: App[]): Promise<void> {
    const { all, problems } = this.withDependencies(apps);

    // Claimed up front so a second batch can't start an app still queued behind this batch's dependencies.
    const fresh = all.filter((a) => !isActive(this.states.get(a.id)));
    for (const app of fresh) {
      this.cancelRestart(app.id);
      this.states.set(app.id, { status: "starting" });
    }

    // Containers usually back the apps (databases, gateways), so apps without declared dependencies
    // still wait for this batch's containers to be up, as they always have.
    const free = (app: App) => !problems.has(app.id) && this.dependenciesOf(app).length === 0;
    const containers = fresh.filter((a) => a.kind === "compose" && free(a));
    const containersUp = Promise.all(containers.map((app) => this.startOne(app)));

    await Promise.all([
      containersUp,
      ...fresh.filter((a) => !containers.includes(a)).map(async (app) => {
        const problem = problems.get(app.id);
        if (problem) return this.block(app, problem);
        if (free(app) && app.kind !== "compose") await containersUp;

        for (const dependency of this.dependenciesOf(app)) {
          const failure = await this.whenReady(dependency);
          if (failure) return this.block(app, failure);
        }
        await this.startOne(app);
      }),
    ]);
  }

  private dependenciesOf(app: App): App[] {
    return (app.dependsOn ?? []).flatMap((id) => this.options.lookup?.(id) ?? []);
  }

  /** The apps plus everything they depend on, and why any of them can't be started. */
  private withDependencies(apps: App[]): { all: App[]; problems: Map<string, string> } {
    const all = new Map<string, App>();
    const problems = new Map<string, string>();
    const visiting = new Set<string>();
    const { lookup } = this.options;

    const visit = (app: App): void => {
      if (all.has(app.id)) return;
      if (visiting.has(app.id)) {
        problems.set(app.id, `${app.name} is part of a dependency cycle`);
        return;
      }
      visiting.add(app.id);
      for (const id of lookup ? app.dependsOn ?? [] : []) {
        const dependency = lookup!(id);
        if (dependency) visit(dependency);
        else problems.set(app.id, `depends on ${id}, which devx can't find`);
      }
      visiting.delete(app.id);
      all.set(app.id, app);
    };

    apps.forEach(visit);
    return { all: [...all.values()], problems };
  }

  /** Resolves to null once the app is ready, or to the reason it won't be. */
  private whenReady(app: App): Promise<string | null> {
    const failure = (state: AppState | undefined): string | null | undefined => {
      switch (state?.status) {
        case "ready": return null;
        case "exited": return `${app.name} exited (${state.code})`;
        case "stopped": return `${app.name} was stopped`;
        case "blocked": return `${app.name} couldn't start`;
        case "starting": return undefined;
        case undefined: return undefined;
      }
    };

    const now = failure(this.states.get(app.id));
    if (now !== undefined) return Promise.resolve(now);
    // Not managed by devx, or left alone because its port was already taken.
    if (!this.states.has(app.id)) {
      return (app.port ? isPortOpen(app.port) : Promise.resolve(false))
        .then((open) => (open ? null : `${app.name} isn't running`));
    }

    return new Promise((resolve) => {
      const finish = (result: string | null) => {
        clearTimeout(timer);
        this.off("ready", onChange).off("exited", onChange).off("stopped", onChange).off("blocked", onChange).off("alreadyRunning", onChange);
        resolve(result);
      };
      const onChange = (changed: App) => {
        if (changed.id !== app.id) return;
        // alreadyRunning clears the state: its port answered, which is all a dependent needs.
        const result = this.states.has(app.id) ? failure(this.states.get(app.id)) : null;
        if (result !== undefined) finish(result);
      };
      const timeoutMs = this.options.readyTimeoutMs ?? READY_TIMEOUT_MS;
      const timer = setTimeout(() => finish(`${app.name} wasn't ready after ${Math.round(timeoutMs / 1000)}s`), timeoutMs);
      this.on("ready", onChange).on("exited", onChange).on("stopped", onChange).on("blocked", onChange).on("alreadyRunning", onChange);
    });
  }

  private block(app: App, reason: string): void {
    this.states.set(app.id, { status: "blocked", reason });
    this.emit("blocked", app, reason);
  }

  async stopApp(app: App): Promise<void> {
    this.cancelRestart(app.id);
    this.crashes.delete(app.id);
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
    for (const id of [...this.restartTimers.keys()]) this.cancelRestart(id);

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

    const command = (this.watches(app) && app.watchCommand) || app.command;
    this.track(app, SHELL_KINDS.has(app.kind)
      ? spawnStreaming(withPort(command[0]!, app.port), [], app.cwd, true, app.port)
      : spawnStreaming(command[0]!, command.slice(1), app.cwd));
  }

  private track(app: App, process: Child): void {
    const entry: Running = { app, process, ready: false, startedAt: Date.now() };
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
        // Only the first URL a run prints: later lines may name other services, such as an API it calls.
        if (match && !entry.ready && !gone()) {
          this.announcedPorts.set(app.id, Number(match[1]));
          markReady(`http://localhost:${match[1]}`);
        }
      });
    }

    if (app.port) {
      const port = app.port;
      waitForPort(port, () => entry.ready || gone())
        .then((open) => open && markReady(`http://localhost:${port}`));
    }

    process.then((result) => {
      if (this.running.get(app.id) === entry) this.running.delete(app.id);
      if (!this.stopping && !this.stoppingIds.has(app.id)) this.exited(app, result.exitCode ?? null, Date.now() - entry.startedAt);
    });
  }

  /** `ranMs` is how long the process ran, or undefined when it never got going, such as a failed compose up. */
  private exited(app: App, code: number | null, ranMs?: number): void {
    this.states.set(app.id, { status: "exited", code });
    this.emit("exited", app, code);
    if (this.restarts(app) && code !== 0 && !this.stopping) this.scheduleRestart(app, ranMs ?? 0);
  }

  private scheduleRestart(app: App, ranMs: number): void {
    const policy = this.restartPolicy;
    const crashes = (ranMs >= policy.stableMs ? 0 : this.crashes.get(app.id) ?? 0) + 1;
    this.crashes.set(app.id, crashes);
    if (crashes > policy.attempts) {
      this.crashes.delete(app.id);
      this.emit("gaveUp", app, crashes - 1);
      return;
    }

    const delayMs = Math.min(policy.firstDelayMs * 2 ** (crashes - 1), policy.maxDelayMs);
    this.restartTimers.set(app.id, setTimeout(() => {
      this.restartTimers.delete(app.id);
      void this.launch([app]);
    }, delayMs));
    this.emit("restarting", app, crashes, delayMs);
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
