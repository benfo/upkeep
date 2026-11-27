import { Command } from "commander";
import pc from "picocolors";
import { loadProject, type Project } from "../discovery/index.js";
import { Runner } from "../runner/runner.js";
import type { App } from "../types.js";
import { attachLogView } from "../view/log-view.js";

export default new Command("start")
  .description("Start a preset or a list of app ids")
  .argument("[targets...]", "preset names or app ids (see devx ls)")
  .option("-w, --watch", "use dotnet watch for .NET apps")
  .action(async (targets: string[], options: { watch?: boolean }) => {
    const project = await loadProject(process.cwd());

    if (targets.length === 0) {
      console.error("Name a preset or app ids to start. See devx ls.");
      process.exitCode = 1;
      return;
    }

    const apps = resolveTargets(project, targets);
    if (!apps) {
      process.exitCode = 1;
      return;
    }

    const runner = new Runner({ watch: options.watch ?? false });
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
