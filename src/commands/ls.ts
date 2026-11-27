import { Command } from "commander";
import pc from "picocolors";
import { loadProject } from "../discovery/index.js";
import type { AppKind } from "../types.js";

const KIND_LABELS: Record<AppKind, string> = {
  dotnet: ".NET",
  node: "Node",
  compose: "Compose",
  custom: "Custom",
};

export default new Command("ls")
  .description("List the apps devx found and the project's presets")
  .action(async () => {
    const { root, apps, config } = await loadProject(process.cwd());
    console.log(pc.dim(root));

    const idWidth = Math.max(...apps.map((a) => a.id.length), 0);
    for (const kind of Object.keys(KIND_LABELS) as AppKind[]) {
      const group = apps.filter((a) => a.kind === kind);
      if (group.length === 0) continue;

      console.log(`\n${pc.bold(KIND_LABELS[kind])}`);
      for (const app of group) {
        const port = app.port ? pc.cyan(`:${app.port}`.padEnd(7)) : " ".repeat(7);
        console.log(`  ${app.id.padEnd(idWidth)}  ${port} ${pc.dim(app.source)}`);
      }
    }

    const presets = Object.entries(config.presets);
    if (presets.length > 0) {
      console.log(`\n${pc.bold("Presets")}`);
      for (const [name, ids] of presets) console.log(`  ${pc.green(name)}  ${pc.dim(ids.join(", "))}`);
    }
  });
