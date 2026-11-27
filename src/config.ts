import { existsSync } from "node:fs";
import { writeFile } from "node:fs/promises";
import path from "node:path";
import { readJson } from "./json.js";
import type { App } from "./types.js";

export const CONFIG_FILE = ".devx.json";

export type CustomApp = { id: string; command: string; cwd?: string; port?: number };

export type AppOverride = { launchProfile?: string; port?: number; dependsOn?: string[]; restart?: boolean; watch?: boolean };

export type Grouping = "folder" | "kind" | "status" | "none";
export type Sorting = "recent" | "used" | "name" | "status";

/** How the service list looked when last changed, so devx opens the same way. */
export type ViewSettings = {
  group: Grouping;
  sort: Sorting;
  runningOnly: boolean;
  sidebar: boolean;
  /** Columns the service list takes, borders included; [ and ] change it. */
  sidebarWidth: number;
  wrap: boolean;
  notify: boolean;
};

export type Usage = { lastStarted: number; starts: number };

export type DevxConfig = {
  presets: Record<string, string[]>;
  custom: CustomApp[];
  overrides: Record<string, AppOverride>;
  /** App ids left out of the service list unless hidden apps are shown. */
  hidden: string[];
  /** App ids that were running the last time devx quit with something running. */
  lastSession: string[];
  /** When true, a plain `devx start` also starts `lastSession`. */
  restoreLastSession: boolean;
  view: ViewSettings;
  /** Per app id, for the recently used and most used sort orders. */
  usage: Record<string, Usage>;
};

const DEFAULT_VIEW: ViewSettings = { group: "folder", sort: "recent", runningOnly: false, sidebar: true, sidebarWidth: 44, wrap: false, notify: true };

const EMPTY: DevxConfig = {
  presets: {},
  custom: [],
  overrides: {},
  hidden: [],
  lastSession: [],
  restoreLastSession: false,
  view: DEFAULT_VIEW,
  usage: {},
};

export async function loadConfig(root: string): Promise<DevxConfig> {
  const file = path.join(root, CONFIG_FILE);
  if (!existsSync(file)) return structuredClone(EMPTY);

  const parsed = await readJson<Partial<DevxConfig>>(file);
  return {
    presets: parsed.presets ?? {},
    custom: parsed.custom ?? [],
    overrides: parsed.overrides ?? {},
    hidden: parsed.hidden ?? [],
    lastSession: parsed.lastSession ?? [],
    restoreLastSession: parsed.restoreLastSession ?? false,
    view: { ...DEFAULT_VIEW, ...parsed.view },
    usage: parsed.usage ?? {},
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
      ...(override.dependsOn && { dependsOn: override.dependsOn }),
      ...(override.restart !== undefined && { restart: override.restart }),
      ...(override.watch !== undefined && { watch: override.watch }),
    };
  });
}
