import pc from "picocolors";
import type { Runner } from "../runner/runner.js";
import type { App } from "../types.js";

const COLOURS = [pc.cyan, pc.magenta, pc.yellow, pc.green, pc.blue, pc.red];

/** Prints every app's output in one terminal, each line tagged with the app's name in its own colour. */
export function attachLogView(runner: Runner, apps: App[]): void {
  const width = Math.min(Math.max(...apps.map((a) => a.name.length)), 24);
  const tags = new Map(
    apps.map((app, i) => [app.id, COLOURS[i % COLOURS.length]!(`[${app.name.slice(0, width).padEnd(width)}]`)]),
  );
  const tag = (app: App) => tags.get(app.id)!;

  const pending = new Set(apps.map((a) => a.id));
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
}
