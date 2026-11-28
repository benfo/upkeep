import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { DevxConfig } from "../config.js";
import type { AppState } from "../runner/runner.js";
import { app, config } from "../testing/fixtures.js";
import type { App } from "../types.js";
import { buildItems, startOrStop, stepLeft, stepRight, type Item, type ListOptions, type Selectable } from "./sidebar.js";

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

describe("stepRight and stepLeft", () => {
  const collapsed: Selectable = { type: "preset", name: "standup", apps: [rs, gateway], expanded: false };
  const expanded: Selectable = { ...collapsed, expanded: true };
  const member: Selectable = { type: "member", preset: "standup", app: gateway };
  const service: Selectable = { type: "app", app: web, label: "web" };

  it("expands a collapsed preset, then enters it at its first member", () => {
    assert.deepEqual(stepRight(collapsed), { type: "expand", preset: "standup" });
    assert.deepEqual(stepRight(expanded), { type: "select", key: `m:standup:${rs.id}` });
  });

  it("goes from a service or member into its logs", () => {
    assert.deepEqual(stepRight(service), { type: "focusLogs" });
    assert.deepEqual(stepRight(member), { type: "focusLogs" });
  });

  it("does nothing to the right of an empty expanded preset", () => {
    assert.deepEqual(stepRight({ ...collapsed, expanded: true, apps: [] }), { type: "none" });
  });

  it("collapses an expanded preset and climbs from a member to its preset", () => {
    assert.deepEqual(stepLeft(expanded), { type: "collapse", preset: "standup" });
    assert.deepEqual(stepLeft(member), { type: "select", key: "p:standup" });
  });

  it("does nothing to the left of a collapsed preset or a service", () => {
    assert.deepEqual(stepLeft(collapsed), { type: "none" });
    assert.deepEqual(stepLeft(service), { type: "none" });
  });
});

describe("startOrStop", () => {
  const checkout: Selectable = { type: "preset", name: "checkout", apps: [rs, web], expanded: false };
  const service: Selectable = { type: "app", app: web, label: "web" };
  const member: Selectable = { type: "member", preset: "checkout", app: web };
  const is = (...ids: string[]) => (a: App) => ids.includes(a.id);
  const none = () => false;

  it("starts a stopped service, member or preset", () => {
    assert.equal(startOrStop(service, none, none), "start");
    assert.equal(startOrStop(member, none, none), "start");
    assert.equal(startOrStop(checkout, none, none), "start");
  });

  it("stops a running service", () => {
    assert.equal(startOrStop(service, is(web.id), none), "stop");
  });

  it("stops a preset when any of its services runs", () => {
    assert.equal(startOrStop(checkout, is(rs.id), none), "stop");
  });

  it("offers to free the port of a stopped service another process holds", () => {
    assert.equal(startOrStop(service, none, is(web.id)), "freePort");
    assert.equal(startOrStop(member, none, is(web.id)), "freePort");
  });

  it("stops rather than frees the port when the service itself runs", () => {
    assert.equal(startOrStop(service, is(web.id), is(web.id)), "stop");
  });

  it("starts a preset even when a member's port is held, leaving the runner to report it", () => {
    assert.equal(startOrStop(checkout, none, is(web.id)), "start");
  });

  it("does nothing with no selection", () => {
    assert.equal(startOrStop(undefined, none, none), null);
  });
});
