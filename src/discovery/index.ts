import { applyOverrides, customApps, loadConfig, type DevxConfig } from "../config.js";
import { findProjectRoot, listFiles } from "../project.js";
import type { App } from "../types.js";
import { discoverCompose } from "./compose.js";
import { discoverDotnet } from "./dotnet.js";
import { discoverNode } from "./node.js";
import { discoverProcfile } from "./procfile.js";

export type Project = { root: string; apps: App[]; config: DevxConfig };

export async function loadProject(cwd: string): Promise<Project> {
  const root = await findProjectRoot(cwd);
  const [files, config] = await Promise.all([listFiles(root), loadConfig(root)]);

  const discovered = (
    await Promise.all([
      discoverDotnet(root, files),
      discoverNode(root, files),
      discoverCompose(root, files),
      discoverProcfile(root, files),
    ])
  ).flat();

  const apps = applyOverrides([...discovered, ...customApps(root, config)], config)
    .sort((a, b) => a.kind.localeCompare(b.kind) || a.id.localeCompare(b.id));

  return { root, apps, config };
}
