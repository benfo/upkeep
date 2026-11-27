import type { Runner } from "../runner/runner.js";

export type Level = "info" | "warn" | "error";

export type LogLine = { appId: string; text: string; event: boolean; level: Level };

const MAX_LINES = 20_000;
const RANK: Record<Level, number> = { info: 0, warn: 1, error: 2 };

const ERROR = /\b(error|errors|fail|failed|failure|fatal|crit|critical|exception|unhandled|panic)\b/i;
const WARN = /\b(warn|warning|warnings)\b/i;
/** Build summaries like "0 Error(s)" mention errors without reporting any. */
const ZERO_COUNT = /\b0 (error|warning)/i;

const OSC_SEQUENCE = /\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)/g;
/** CSI sequences other than colours (ending in m): cursor moves, line clears and the like. */
const NON_COLOUR_CSI = /\x1b\[[0-9;?]*[A-Za-ln-z@`]/g;
/** C0 controls except ESC, which the colour codes still need. */
const CONTROL = /[\x00-\x1a\x1c-\x1f\x7f]/g;

/**
 * Makes a line safe to draw in a fixed-size pane. Tabs and cursor controls would otherwise
 * move the terminal cursor and draw over the borders. A progress line rewritten with \r keeps its last state.
 */
export function cleanLine(raw: string): string {
  const lastState = raw.replace(/[\r\n]+$/, "").split("\r").pop() ?? "";
  return lastState
    .replace(OSC_SEQUENCE, "")
    .replace(NON_COLOUR_CSI, "")
    .replace(/\t/g, "    ")
    .replace(CONTROL, "");
}

/** Guesses a line's level from its text; stderr alone isn't trusted because many tools log everything there. */
export function levelOf(text: string, stderr: boolean): Level {
  if (ZERO_COUNT.test(text)) return "info";
  if (ERROR.test(text)) return "error";
  if (WARN.test(text) || stderr) return "warn";
  return "info";
}

/** Every app's output in arrival order, so one app's view and the combined view read from the same place. */
export class LogStore {
  private lines: LogLine[] = [];
  private readonly errorCounts = new Map<string, number>();
  /** Bumped on every change so the UI can tell whether it needs to redraw. */
  version = 0;

  constructor(runner: Runner) {
    runner.on("starting", (app) => {
      this.errorCounts.delete(app.id);
      this.add(app.id, `starting ${app.id}`, true, "info");
    });
    runner.on("output", (app, raw, stream) => {
      const line = cleanLine(raw);
      this.add(app.id, line, false, levelOf(line, stream === "stderr"));
    });
    runner.on("ready", (app, url) => this.add(app.id, `ready ${url ?? ""}`, true, "info"));
    runner.on("alreadyRunning", (app) => this.add(app.id, `port ${app.port} is already in use, leaving it alone`, true, "warn"));
    runner.on("exited", (app, code) => this.add(app.id, `exited with code ${code}`, true, code === 0 ? "info" : "error"));
    runner.on("stopped", (app) => this.add(app.id, "stopped", true, "info"));
    runner.on("blocked", (app, reason) => this.add(app.id, `not started: ${reason}`, true, "error"));
    runner.on("restarting", (app, attempt, delayMs) => this.add(app.id, `restarting in ${seconds(delayMs)} (crash ${attempt} in a row)`, true, "warn"));
    runner.on("gaveUp", (app, crashes) => this.add(app.id, `crashed ${crashes + 1} times in a row, not restarting again`, true, "error"));
  }

  errorCount(appId: string): number {
    return this.errorCounts.get(appId) ?? 0;
  }

  /** The last `count` lines at `minLevel` or above from the given apps, skipping the newest `offset`. */
  tail(appIds: ReadonlySet<string>, minLevel: Level, count: number, offset: number): { lines: LogLine[]; total: number } {
    const matching = this.lines.filter((l) => appIds.has(l.appId) && RANK[l.level] >= RANK[minLevel]);
    const end = Math.max(matching.length - offset, 0);
    return { lines: matching.slice(Math.max(end - count, 0), end), total: matching.length };
  }

  private add(appId: string, text: string, event: boolean, level: Level): void {
    this.lines.push({ appId, text, event, level });
    if (this.lines.length > MAX_LINES * 1.2) this.lines = this.lines.slice(-MAX_LINES);
    if (level === "error") this.errorCounts.set(appId, this.errorCount(appId) + 1);
    this.version++;
  }
}

/** "1s", "2.5s": restart delays as people read them. */
export const seconds = (ms: number) => `${Math.round(ms / 100) / 10}s`;
