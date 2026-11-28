import { Text } from "ink";
import type { DevxConfig, Grouping, Sorting } from "../config.js";
import { isActive, type AppState, type Runner } from "../runner/runner.js";
import { KIND_LABELS, type App } from "../types.js";
import type { PortOwner } from "../runner/port-owner.js";
import type { LogStore } from "./log-store.js";

export type Item =
  | { type: "header"; label: string }
  | { type: "preset"; name: string; apps: App[]; expanded: boolean }
  /** One of an expanded preset's apps, listed under it. */
  | { type: "member"; preset: string; app: App }
  /** `label` drops whatever the group header already says, such as the folder. */
  | { type: "app"; app: App; label: string };

export type Selectable = Exclude<Item, { type: "header" }>;

export type ListOptions = {
  filter: string;
  showHidden: boolean;
  expanded: ReadonlySet<string>;
  /** When set, only these apps are listed and presets are left out. */
  only: ((app: App) => boolean) | null;
  stateOf: (app: App) => AppState | undefined;
};

const STATUS_GROUPS = ["Exited", "Blocked", "Running", "Stopped", "Not started"] as const;

function statusGroup(state: AppState | undefined): (typeof STATUS_GROUPS)[number] {
  if (state?.status === "exited") return "Exited";
  if (state?.status === "blocked") return "Blocked";
  if (isActive(state)) return "Running";
  if (state?.status === "stopped") return "Stopped";
  return "Not started";
}

/** Projects sit one folder below their group (backend/Platform.Api/<project>); compose and Procfile services in their file's folder. */
function folderOf(app: App): string {
  if (app.kind === "custom") return "custom";
  const levels = app.kind === "compose" || app.kind === "procfile" ? 1 : 2;
  const folder = app.source.split("/").slice(0, -levels).join("/");
  return folder || "repo root";
}

function groupOf(app: App, group: Grouping, stateOf: ListOptions["stateOf"]): string {
  switch (group) {
    case "folder": return folderOf(app);
    case "kind": return KIND_LABELS[app.kind];
    case "status": return statusGroup(stateOf(app));
    case "none": return "";
  }
}

function groupOrder(group: Grouping, labels: string[]): string[] {
  if (group === "kind") return Object.values(KIND_LABELS).filter((l) => labels.includes(l));
  if (group === "status") return STATUS_GROUPS.filter((l) => labels.includes(l));
  return [...labels].sort((a, b) => a.localeCompare(b));
}

function compareApps(sort: Sorting, usage: DevxConfig["usage"], stateOf: ListOptions["stateOf"]) {
  const byName = (a: App, b: App) => shortName(a.id).localeCompare(shortName(b.id));
  const statusRank = (app: App) => STATUS_GROUPS.indexOf(statusGroup(stateOf(app)));
  return (a: App, b: App) => {
    switch (sort) {
      case "recent": return (usage[b.id]?.lastStarted ?? 0) - (usage[a.id]?.lastStarted ?? 0) || byName(a, b);
      case "used": return (usage[b.id]?.starts ?? 0) - (usage[a.id]?.starts ?? 0) || byName(a, b);
      case "status": return statusRank(a) - statusRank(b) || byName(a, b);
      case "name": return byName(a, b);
    }
  };
}

export function buildItems(allApps: App[], config: DevxConfig, options: ListOptions): Item[] {
  const matches = (text: string) => text.toLowerCase().includes(options.filter.toLowerCase());
  const byId = new Map(allApps.map((a) => [a.id, a]));
  const hidden = new Set(config.hidden);
  const items: Item[] = [];

  const presets = options.only ? [] : Object.entries(config.presets).filter(([name]) => matches(name));
  if (presets.length > 0) items.push({ type: "header", label: "Presets" });
  for (const [name, ids] of presets) {
    const apps = ids.flatMap((id) => byId.get(id) ?? []);
    const expanded = options.expanded.has(name);
    items.push({ type: "preset", name, apps, expanded });
    if (expanded) for (const app of apps) items.push({ type: "member", preset: name, app });
  }

  const { group, sort } = config.view;
  const apps = allApps
    .filter((a) => matches(a.id) && (options.showHidden || !hidden.has(a.id)) && (!options.only || options.only(a)))
    .sort(compareApps(sort, config.usage, options.stateOf));

  const groups = new Map<string, App[]>();
  for (const app of apps) {
    const label = groupOf(app, group, options.stateOf);
    groups.set(label, [...(groups.get(label) ?? []), app]);
  }

  for (const label of groupOrder(group, [...groups.keys()])) {
    if (label) items.push({ type: "header", label });
    for (const app of groups.get(label)!) {
      items.push({ type: "app", app, label: group === "folder" ? app.name : shortName(app.id) });
    }
  }
  return items;
}

/** The slice of the list that fits, scrolled so the selected row stays in view. */
export function visibleWindow(items: Item[], selected: Selectable | undefined, height: number): { rows: Item[]; start: number } {
  const index = selected ? items.indexOf(selected) : 0;
  const start = Math.min(Math.max(index - Math.floor(height / 2), 0), Math.max(items.length - height, 0));
  return { rows: items.slice(start, start + height), start };
}

export const keyOf = (item: Item): string => {
  switch (item.type) {
    case "header": return `h:${item.label}`;
    case "preset": return `p:${item.name}`;
    case "member": return `m:${item.preset}:${item.app.id}`;
    case "app": return item.app.id;
  }
};

/** What → or ← does to the list, the way a file tree works: right goes deeper, left backs out. */
export type TreeStep =
  | { type: "expand"; preset: string }
  | { type: "collapse"; preset: string }
  | { type: "select"; key: string }
  | { type: "focusLogs" }
  | { type: "none" };

/** → expands a collapsed preset, enters an expanded one, and goes on from a service into its logs. */
export function stepRight(item: Selectable | undefined): TreeStep {
  if (!item) return { type: "none" };
  if (item.type !== "preset") return { type: "focusLogs" };
  if (!item.expanded) return { type: "expand", preset: item.name };
  const first = item.apps[0];
  return first ? { type: "select", key: keyOf({ type: "member", preset: item.name, app: first }) } : { type: "none" };
}

/** ← collapses an expanded preset and climbs from a member to its preset. */
export function stepLeft(item: Selectable | undefined): TreeStep {
  if (item?.type === "preset" && item.expanded) return { type: "collapse", preset: item.name };
  if (item?.type === "member") return { type: "select", key: keyOf({ type: "preset", name: item.preset, apps: [], expanded: true }) };
  return { type: "none" };
}

/**
 * What s does to the selection: stop it if anything in it runs (or waits to restart), otherwise start it.
 * A stopped service whose port another process holds offers to free the port instead, since starting would fail.
 */
export function startOrStop(
  item: Selectable | undefined,
  running: (app: App) => boolean,
  portHeld: (app: App) => boolean,
): "start" | "stop" | "freePort" | null {
  const apps = appsOf(item);
  if (apps.length === 0) return null;
  if (apps.some(running)) return "stop";
  if (item!.type !== "preset" && portHeld(apps[0]!)) return "freePort";
  return "start";
}

export const appsOf = (item: Selectable | undefined): App[] =>
  !item ? [] : item.type === "preset" ? item.apps : [item.app];

/** Drops the "dotnet:"-style kind prefix; the list headers already say it. */
export const shortName = (id: string) => id.slice(id.indexOf(":") + 1);

type RowProps = {
  item: Item;
  active: boolean;
  runner: Runner;
  logs: LogStore;
  /** Apps whose port something else holds, with that process where known. */
  busy: ReadonlyMap<string, PortOwner | null>;
  pinned: ReadonlySet<string>;
  hidden: ReadonlySet<string>;
};

export function SidebarRow({ item, active, runner, logs, busy, pinned, hidden }: RowProps) {
  if (item.type === "header") return <Text bold color="gray">{item.label}</Text>;

  const pointer = active ? <Text color="cyan">›</Text> : " ";
  if (item.type === "preset") {
    const up = item.apps.filter((a) => isActive(runner.state(a.id))).length;
    return (
      <Text wrap="truncate-end" inverse={active}>
        {pointer} <Text color="green">{item.expanded ? "▾" : "★"}</Text> {item.name} <Text dimColor>{`${up}/${item.apps.length}`}</Text>
      </Text>
    );
  }

  const { app } = item;
  const errors = logs.errorCount(app.id);
  const port = runner.portOf(app);
  return (
    <Text wrap="truncate-end" inverse={active}>
      {pointer}{item.type === "member" ? <Text dimColor>  └</Text> : " "}
      {statusDot(app, runner, busy)}{pinned.has(app.id) ? <Text color="magenta">◆</Text> : " "}
      <Text dimColor={hidden.has(app.id)}>{item.type === "app" ? item.label : shortName(app.id)}</Text>
      {port ? <Text dimColor>{` :${port}`}</Text> : ""}
      {errors > 0 && <Text color="red">{` ${errors} ${errors === 1 ? "error" : "errors"}`}</Text>}
      {runner.restarts(app) && <Text dimColor> ↻</Text>}
      {runner.watches(app) && <Text dimColor> ◉</Text>}
      {hidden.has(app.id) && <Text color="yellow" dimColor> hidden</Text>}
    </Text>
  );
}

/** Who holds a busy port, short enough for the list: "dotnet 1234", "container db-1" or "in use". */
export function holderLabel(owner: PortOwner | null): string {
  if (!owner) return "in use";
  if (owner.docker) return owner.container ? `container ${owner.container.name}` : "container";
  return `${owner.name.replace(/\.exe$/i, "")} ${owner.pid}`;
}

function statusDot(app: App, runner: Runner, busy: ReadonlyMap<string, PortOwner | null>) {
  const state = runner.state(app.id);
  if (state?.status === "ready") return <Text color="green">●</Text>;
  if (state?.status === "starting") return <Text color="green">◌</Text>;
  if (runner.restartPending(app.id)) return <Text color="yellow">↻</Text>;
  if (state?.status === "exited") return <Text color="red">●</Text>;
  if (state?.status === "blocked") return <Text color="red">⊘</Text>;
  if (busy.has(app.id)) return <Text color="yellow">●</Text>;
  if (state?.status === "stopped") return <Text dimColor>○</Text>;
  return " ";
}
