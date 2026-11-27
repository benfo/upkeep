import pc from "picocolors";
import type { Runner } from "../runner/runner.js";
import type { App } from "../types.js";

const COLOURS = [pc.cyan, pc.magenta, pc.yellow, pc.green, pc.blue, pc.red];

/** Prints every app's output in one stream, each line tagged with the app's name in its own colour. */
export function attachLogView(runner: Runner, apps: App[]): void {
  const width = Math.min(Math.max(...apps.map((a) => a.name.length)), 24);
  // Tags are made on first sight, because dependencies the runner starts aren't in `apps`.
  const tags = new Map<string, string>();
  const tag = (app: App) => {
    if (!tags.has(app.id)) {
      tags.set(app.id, COLOURS[tags.size % COLOURS.length]!(`[${app.name.slice(0, width).padEnd(width)}]`));
    }
    return tags.get(app.id)!;
  };

  const pending = new Set(apps.map((a) => a.id));
  // A dependency starts before its dependents can settle, so adding it here never comes too late.
  runner.on("starting", (app) => pending.add(app.id));
  const summary: string[] = [];
  const settle = (app: App, line: string) => {
    summary.push(line);
    pending.delete(app.id);
    if (pending.size === 0) {
      console.log(`\n${pc.bold("All up")}\n${summary.map((l) => `  ${l}`).join("\n")}\n${pc.dim("Ctrl+C stops everything devx started.")}\n`);
    }
  };

  runner.on("starting", (app) => console.log(`${tag(app)} ${pc.dim(`starting ${app.id}`)}`));
  runner.on("output", (app, line, stream) => console.log(`${tag(app)} ${stream === "stderr" ? pc.red(line) : line}`));

  runner.on("ready", (app, url) => {
    console.log(`${tag(app)} ${pc.green("ready")} ${url ?? ""}`);
    settle(app, `${pc.green("●")} ${app.name.padEnd(width)} ${url ?? ""}`);
  });

  runner.on("alreadyRunning", (app) => {
    console.log(`${tag(app)} ${pc.yellow(`port ${app.port} is already in use, leaving it alone`)}`);
    settle(app, `${pc.yellow("●")} ${app.name.padEnd(width)} http://localhost:${app.port} ${pc.dim("(already running)")}`);
  });

  runner.on("exited", (app, code) => {
    console.log(`${tag(app)} ${pc.red(`exited with code ${code}`)}`);
    if (pending.has(app.id)) settle(app, `${pc.red("●")} ${app.name.padEnd(width)} ${pc.red(`exited (${code})`)}`);
  });

  runner.on("restarting", (app, attempt, delayMs) =>
    console.log(`${tag(app)} ${pc.yellow(`restarting in ${Math.round(delayMs / 100) / 10}s (crash ${attempt} in a row)`)}`));
  runner.on("gaveUp", (app, crashes) => console.log(`${tag(app)} ${pc.red(`crashed ${crashes + 1} times in a row, not restarting again`)}`));

  runner.on("blocked", (app, reason) => {
    console.log(`${tag(app)} ${pc.red(`not started: ${reason}`)}`);
    settle(app, `${pc.red("⊘")} ${app.name.padEnd(width)} ${pc.red(reason)}`);
  });
}
