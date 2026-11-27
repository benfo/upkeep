import { Command } from "commander";
import pc from "picocolors";
import { loadProject, type Project } from "../discovery/index.js";
import { Runner } from "../runner/runner.js";
import { runTui } from "../tui/index.js";
import type { App } from "../types.js";
import { attachLogView } from "../view/log-view.js";

export default new Command("start")
  .description("Open the service list, starting a preset or app ids straight away if given")
  .argument("[targets...]", "preset names or app ids (see devx ls)")
  .option("-w, --watch", "use dotnet watch for .NET apps")
  .option("-l, --last", "also start what was running when devx last quit")
  .action(async (requested: string[], options: { watch?: boolean; last?: boolean }) => {
    const project = await loadProject(process.cwd());
    const interactive = Boolean(process.stdin.isTTY && process.stdout.isTTY);

    // Apps from the last session may have been removed since, so those are skipped rather than reported.
    const known = new Set(project.apps.map((a) => a.id));
    const restore = options.last || project.config.restoreLastSession;
    const targets = [...requested, ...(restore ? project.config.lastSession.filter((id) => known.has(id)) : [])];

    if (targets.length === 0 && !interactive) {
      console.error("Name a preset or app ids to start. See devx ls.");
      process.exitCode = 1;
      return;
    }

    const apps = resolveTargets(project, targets);
    if (!apps) {
      process.exitCode = 1;
      return;
    }

    const byId = new Map(project.apps.map((a) => [a.id, a]));
    const runner = new Runner({ watch: options.watch ?? false, lookup: (id) => byId.get(id) });
    if (interactive) return runTui(project, runner, apps);

    attachLogView(runner, apps);

    let stops = 0;
    process.on("SIGINT", async () => {
      if (++stops > 1) process.exit(130);
      console.log(pc.dim("\nStopping… (Ctrl+C again to force)"));
      await runner.stop();
      process.exit(0);
    });

    await runner.start(apps);
  });

function resolveTargets(project: Project, targets: string[]): App[] | null {
  const byId = new Map(project.apps.map((a) => [a.id, a]));
  const ids = targets.flatMap((t) => project.config.presets[t] ?? [t]);

  const unknown = ids.filter((id) => !byId.has(id));
  if (unknown.length > 0) {
    for (const id of unknown) {
      const hint = project.apps.find((a) => a.id.toLowerCase().includes(id.toLowerCase()));
      console.error(`Unknown preset or app: ${id}${hint ? ` (did you mean ${hint.id}?)` : ""}`);
    }
    return null;
  }

  return [...new Set(ids)].map((id) => byId.get(id)!);
}
