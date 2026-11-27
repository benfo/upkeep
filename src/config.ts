import { existsSync } from "node:fs";
import { writeFile } from "node:fs/promises";
import path from "node:path";
import { readJson } from "./json.js";
import type { App } from "./types.js";

export const CONFIG_FILE = ".devx.json";

export type CustomApp = { id: string; command: string; cwd?: string; port?: number };

export type AppOverride = { launchProfile?: string; port?: number };

export type DevxConfig = {
  presets: Record<string, string[]>;
  custom: CustomApp[];
  overrides: Record<string, AppOverride>;
};

const EMPTY: DevxConfig = { presets: {}, custom: [], overrides: {} };

export async function loadConfig(root: string): Promise<DevxConfig> {
  const file = path.join(root, CONFIG_FILE);
  if (!existsSync(file)) return structuredClone(EMPTY);

  const parsed = await readJson<Partial<DevxConfig>>(file);
  return {
    presets: parsed.presets ?? {},
    custom: parsed.custom ?? [],
    overrides: parsed.overrides ?? {},
  };
}

export async function saveConfig(root: string, config: DevxConfig): Promise<void> {
  await writeFile(path.join(root, CONFIG_FILE), `${JSON.stringify(config, null, 2)}\n`);
}

export function customApps(root: string, config: DevxConfig): App[] {
  return config.custom.map((c) => ({
    id: c.id,
    kind: "custom",
    name: c.id,
    source: CONFIG_FILE,
    cwd: path.resolve(root, c.cwd ?? "."),
    port: c.port ?? null,
    command: [c.command],
    watchCommand: null,
  }));
}

export function applyOverrides(apps: App[], config: DevxConfig): App[] {
  return apps.map((app) => {
    const override = config.overrides[app.id];
    if (!override) return app;

    const withProfile = (command: string[] | null) => {
      if (!command || !override.launchProfile) return command;
      const index = command.indexOf("--launch-profile");
      return index === -1
        ? [...command, "--launch-profile", override.launchProfile]
        : command.map((arg, i) => (i === index + 1 ? override.launchProfile! : arg));
    };

    return {
      ...app,
      port: override.port ?? app.port,
      command: withProfile(app.command)!,
      watchCommand: withProfile(app.watchCommand),
    };
  });
}
