import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { DevxConfig } from "../config.js";
import type { AppState } from "../runner/runner.js";
import { app, config } from "../testing/fixtures.js";
import type { App } from "../types.js";
import { buildItems, type Item, type ListOptions } from "./sidebar.js";

const rs = app("dotnet:Platform.Api.RS", "dotnet", "backend/Platform.Api/Platform.Api.RS/Platform.Api.RS.csproj");
const dashboard = app("dotnet:Platform.Dashboard", "dotnet", "backend/Platform.Api/Platform.Dashboard/Platform.Dashboard.csproj");
const web = app("node:web", "node", "frontend/apps/web/package.json");
const gateway = app("compose:infra/proxy:proxy", "compose", "infra/proxy/docker-compose.yaml");
const pg = app("compose:pg", "compose", "docker-compose.yml");
const apps = [rs, dashboard, web, gateway, pg];

const options = (change: Partial<ListOptions> = {}): ListOptions => ({
  filter: "",
  showHidden: false,
  expanded: new Set(),
  only: null,
  stateOf: () => undefined,
  ...change,
});

async function list(configChange: Partial<DevxConfig>, change: Partial<ListOptions> = {}, from: App[] = apps) {
  const base = await config();
  return outline(buildItems(from, { ...base, ...configChange, view: { ...base.view, ...configChange.view } }, options(change)));
}

/** Headers as "# label", rows as their id, so a whole list compares in one assertion. */
const outline = (items: Item[]) =>
  items.map((i) => (i.type === "header" ? `# ${i.label}` : i.type === "preset" ? `* ${i.name}` : i.app.id));

describe("buildItems", () => {
  it("groups projects by the folder above them and compose services by their file's folder", async () => {
    assert.deepEqual(await list({ view: { group: "folder", sort: "name", runningOnly: false, sidebar: true, sidebarWidth: 44, wrap: false, notify: true } }), [
      "# backend/Platform.Api", rs.id, dashboard.id,
      "# frontend/apps", web.id,
      "# infra/proxy", gateway.id,
      "# repo root", pg.id,
    ]);
  });

  it("puts the most recently started first, then the most started", async () => {
    const usage = { [web.id]: { lastStarted: 300, starts: 1 }, [pg.id]: { lastStarted: 100, starts: 9 } };
    const flat = { group: "none", runningOnly: false, sidebar: true, sidebarWidth: 44, wrap: false, notify: true } as const;

    assert.deepEqual((await list({ usage, view: { ...flat, sort: "recent" } })).slice(0, 2), [web.id, pg.id]);
    assert.deepEqual((await list({ usage, view: { ...flat, sort: "used" } })).slice(0, 2), [pg.id, web.id]);
  });

  it("leaves hidden services out unless they are being shown", async () => {
    const hidden = [web.id];
    assert.ok(!(await list({ hidden })).includes(web.id));
    assert.ok((await list({ hidden }, { showHidden: true })).includes(web.id));
  });

  it("lists only the apps the running-only check allows, without presets", async () => {
    const states: Record<string, AppState> = { [rs.id]: { status: "ready", url: null } };
    const items = await list(
      { presets: { standup: [rs.id] }, view: { group: "none", sort: "name", runningOnly: true, sidebar: true, sidebarWidth: 44, wrap: false, notify: true } },
      { only: (a) => a.id in states, stateOf: (a) => states[a.id] },
    );
    assert.deepEqual(items, [rs.id]);
  });

  it("lists an expanded preset's services under it", async () => {
    const items = buildItems(apps, { ...(await config()), presets: { standup: [rs.id, gateway.id] } }, options({ expanded: new Set(["standup"]) }));
    const members = items.filter((i) => i.type === "member").map((i) => i.type === "member" && i.app.id);
    assert.deepEqual(members, [rs.id, gateway.id]);
  });

  it("filters presets and services by name, case-insensitively", async () => {
    const items = await list({ presets: { standup: [rs.id], other: [] } }, { filter: "STAND" });
    assert.deepEqual(items, ["# Presets", "* standup"]);
  });
});
