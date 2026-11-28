import type { App } from "../types.js";
import type { Selectable } from "./sidebar.js";
import type { MenuEntry } from "./widgets.js";

export type MenuAction = MenuEntry & { run: () => void };

/** How the selected service is set up now, so the menu can show each setting's state. */
export type MenuState = {
  restarts: (app: App) => boolean;
  watches: (app: App) => boolean;
  hidden: (app: App) => boolean;
  running: number;
};

export type MenuActions = {
  toggleRestart: (app: App) => void;
  toggleWatch: (app: App) => void;
  toggleHidden: (app: App) => void;
  addToPreset: (app: App) => void;
  removeFromPreset: (preset: string, app: App) => void;
  renamePreset: (name: string) => void;
  deletePreset: (name: string) => void;
  newPreset: () => void;
};

const onOff = (on: boolean) => (on ? "on" : "off");

/** What m offers for the selected row: its settings, and the preset actions that apply to it. */
export function selectionMenu(item: Selectable | undefined, state: MenuState, actions: MenuActions): MenuAction[] {
  if (!item) return [];
  const newPreset = {
    key: "n",
    label: "new preset from everything running",
    value: `${state.running} running`,
    run: actions.newPreset,
  };
  if (item.type === "preset") {
    const { name } = item;
    return [
      { key: "r", label: "rename", run: () => actions.renamePreset(name) },
      { key: "d", label: "delete", value: "asks first", run: () => actions.deletePreset(name) },
      newPreset,
    ];
  }
  const { app } = item;
  return [
    { key: "a", label: "auto-restart after a crash", value: onOff(state.restarts(app)), run: () => actions.toggleRestart(app) },
    ...(app.watchCommand
      ? [{ key: "w", label: "dotnet watch", value: onOff(state.watches(app)), run: () => actions.toggleWatch(app) }]
      : []),
    { key: "h", label: "hidden from the list", value: onOff(state.hidden(app)), run: () => actions.toggleHidden(app) },
    { key: "p", label: "add to a preset", run: () => actions.addToPreset(app) },
    ...(item.type === "member"
      ? [{ key: "x", label: `remove from ${item.preset}`, run: () => actions.removeFromPreset(item.preset, app) }]
      : []),
    newPreset,
  ];
}
