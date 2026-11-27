import { loadConfig, type DevxConfig } from "../config.js";
import type { App, AppKind } from "../types.js";

/** An app as discovery would produce it; only id, kind and source vary between tests. */
export function app(id: string, kind: AppKind, source: string, extra: Partial<App> = {}): App {
  return {
    id,
    kind,
    name: id.slice(id.lastIndexOf(":") + 1).split("/").pop()!,
    source,
    cwd: ".",
    port: null,
    command: ["node", "-e", ""],
    watchCommand: null,
    ...extra,
  };
}

/** A custom app whose whole command runs in a shell, which is how the runner starts custom entries. */
export function script(id: string, code: string, extra: Partial<App> = {}): App {
  return app(id, "custom", ".devx.json", { command: [`node -e "${code}"`], cwd: process.cwd(), ...extra });
}

/** The config devx uses when a repo has no .devx.json, with any fields replaced. */
export async function config(change: Partial<DevxConfig> = {}): Promise<DevxConfig> {
  return { ...(await loadConfig("a folder that does not exist")), ...change };
}
