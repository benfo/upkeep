import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { app } from "../testing/fixtures.js";
import type { App } from "../types.js";
import { selectionMenu, type MenuActions, type MenuState } from "./menu.js";
import type { Selectable } from "./sidebar.js";

const orders = app("dotnet:Acme.Orders", "dotnet", "backend/Acme.Orders/Acme.Orders.csproj", { watchCommand: ["dotnet", "watch"] });
const storefront = app("node:storefront", "node", "frontend/storefront/package.json");

const state = (change: Partial<MenuState> = {}): MenuState => ({
  restarts: () => false,
  watches: () => false,
  hidden: () => false,
  running: 2,
  ...change,
});

/** Records each action as "name arg…", so a test can run a menu key and see what it asked for. */
function recorder() {
  const calls: string[] = [];
  const record = (name: string) => (...args: (App | string)[]) =>
    void calls.push([name, ...args.map((a) => (typeof a === "string" ? a : a.id))].join(" "));
  const actions: MenuActions = {
    toggleRestart: record("toggleRestart"),
    toggleWatch: record("toggleWatch"),
    toggleHidden: record("toggleHidden"),
    addToPreset: record("addToPreset"),
    removeFromPreset: record("removeFromPreset"),
    renamePreset: record("renamePreset"),
    deletePreset: record("deletePreset"),
    newPreset: record("newPreset"),
  };
  return { calls, actions };
}

const keys = (item: Selectable, s = state()) => selectionMenu(item, s, recorder().actions).map((e) => e.key);

describe("selectionMenu", () => {
  const service: Selectable = { type: "app", app: storefront, label: "storefront" };
  const dotnet: Selectable = { type: "app", app: orders, label: "Acme.Orders" };
  const preset: Selectable = { type: "preset", name: "checkout", apps: [orders, storefront], expanded: true };
  const member: Selectable = { type: "member", preset: "checkout", app: storefront };

  it("offers a service its settings and preset actions, without dotnet watch", () => {
    assert.deepEqual(keys(service), ["a", "h", "p", "n"]);
  });

  it("adds dotnet watch for a .NET service", () => {
    assert.deepEqual(keys(dotnet), ["a", "w", "h", "p", "n"]);
  });

  it("offers a preset rename, delete and a new preset", () => {
    assert.deepEqual(keys(preset), ["r", "d", "n"]);
  });

  it("lets a preset member be removed from its preset", () => {
    assert.deepEqual(keys(member), ["a", "h", "p", "x", "n"]);
    assert.equal(selectionMenu(member, state(), recorder().actions).find((e) => e.key === "x")?.label, "remove from checkout");
  });

  it("shows each setting's current state", () => {
    const entries = selectionMenu(dotnet, state({ restarts: () => true, hidden: () => true }), recorder().actions);
    const value = (key: string) => entries.find((e) => e.key === key)?.value;
    assert.deepEqual([value("a"), value("w"), value("h")], ["on", "off", "on"]);
  });

  it("runs the matching action with the selected service or preset", () => {
    const { calls, actions } = recorder();
    const run = (item: Selectable, key: string) => selectionMenu(item, state(), actions).find((e) => e.key === key)!.run();
    run(dotnet, "a");
    run(dotnet, "w");
    run(service, "h");
    run(service, "p");
    run(member, "x");
    run(preset, "r");
    run(preset, "d");
    run(preset, "n");
    assert.deepEqual(calls, [
      `toggleRestart ${orders.id}`,
      `toggleWatch ${orders.id}`,
      `toggleHidden ${storefront.id}`,
      `addToPreset ${storefront.id}`,
      `removeFromPreset checkout ${storefront.id}`,
      "renamePreset checkout",
      "deletePreset checkout",
      "newPreset",
    ]);
  });

  it("is empty with nothing selected", () => {
    assert.deepEqual(selectionMenu(undefined, state(), recorder().actions), []);
  });
});
