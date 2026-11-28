import { Box, Text, useInput, useWindowSize, type Key } from "ink";
import path from "node:path";
import open from "open";
import { useEffect, useMemo, useRef, useState } from "react";
import { saveConfig, type DevxConfig, type Grouping, type Sorting, type ViewSettings } from "../config.js";
import type { Project } from "../discovery/index.js";
import { describeOwner, findPortOwners, stopContainer, stopProcess, type PortOwner } from "../runner/port-owner.js";
import { isActive, type Runner } from "../runner/runner.js";
import type { App } from "../types.js";
import { useBusyPorts, useListenerPid, useMouse, useNotice, usePolled, useTerminalFocus } from "./hooks.js";
import { notify, setTerminalTitle } from "./notify.js";
import { copyToClipboard, openInEditor, plainText } from "./log-export.js";
import { fitToHeight, lineAtRow, rowsOf } from "./log-rows.js";
import { findMatches, matchAtOrBefore, nextMatch, splitOnMatches } from "./log-search.js";
import { Palette, searchCommands, type PaletteCommand } from "./palette.js";
import { seconds, type Level, type LogStore } from "./log-store.js";
import {
  appsOf,
  buildItems,
  holderLabel,
  keyOf,
  shortName,
  SidebarRow,
  stepLeft,
  startOrStop,
  stepRight,
  visibleWindow,
  type Selectable,
  type TreeStep,
} from "./sidebar.js";
import { selectionMenu } from "./menu.js";
import { Footer, Help, Menu, Scrollbar, type Confirm, type Prompt } from "./widgets.js";

const COLOURS = ["cyan", "magenta", "yellow", "green", "blue", "red"] as const;
const MIN_SIDEBAR_WIDTH = 24;
/** Room the logs keep however wide the list is made. */
const MIN_LOG_WIDTH = 30;
const SIDEBAR_STEP = 4;
/** Screen rows (1-based) of the first list item and first log line: border, then the pane's title. */
const FIRST_LIST_ROW = 3;
const FIRST_LOG_ROW = 3;
const WHEEL_LINES = 3;
const DOUBLE_CLICK_MS = 400;
/** A start taking at least this long gets a "ready" notification, since you've probably switched away. */
const SLOW_START_MS = 10_000;

const NEXT_LEVEL: Record<Level, Level> = { info: "warn", warn: "error", error: "info" };
const LEVEL_TITLES: Record<Level, string> = { info: "", warn: " · warnings and errors", error: " · errors only" };
const LEVEL_COLOURS: Record<Level, string | undefined> = { info: undefined, warn: "yellow", error: "red" };
const NEXT_GROUP: Record<Grouping, Grouping> = { folder: "kind", kind: "status", status: "none", none: "folder" };
const NEXT_SORT: Record<Sorting, Sorting> = { recent: "used", used: "name", name: "status", status: "recent" };
const SORT_NAMES: Record<Sorting, string> = { recent: "recently used", used: "most used", name: "name", status: "status" };

type Pane = "list" | "logs";
type Overlay = "help" | "view" | "menu" | "palette" | null;

type Props = { project: Project; runner: Runner; logs: LogStore; quit: () => void };

export function Tui({ project, runner, logs, quit }: Props) {
  const { columns, rows } = useWindowSize();
  usePolled(() => logs.version, 100);
  const [busy, recheckBusy] = useBusyPorts(project.apps, runner);
  const [notice, showNotice] = useNotice();

  const [config, setConfig] = useState(project.config);
  /** The latest config, for event handlers that outlive the render they were created in. */
  const configRef = useRef(config);
  const saving = useRef<Promise<void>>(Promise.resolve());

  const [focus, setFocus] = useState<Pane>("list");
  const [overlay, setOverlay] = useState<Overlay>(null);
  const [paletteQuery, setPaletteQuery] = useState("");
  const [paletteIndex, setPaletteIndex] = useState(0);
  const [filter, setFilter] = useState("");
  const [filtering, setFiltering] = useState(false);
  /** The selected row by identity, so it stays put when sorting or filtering moves rows around. */
  const [selectedKey, setSelectedKey] = useState<string | null>(null);
  const [combined, setCombined] = useState(false);
  const [pinned, setPinned] = useState<ReadonlySet<string>>(new Set());
  const [expanded, setExpanded] = useState<ReadonlySet<string>>(new Set());
  const [showHidden, setShowHidden] = useState(false);
  const [level, setLevel] = useState<Level>("info");
  const [offset, setOffset] = useState(0);
  /** The highlighted log line, counted up from the newest line on screen. */
  const [logCursor, setLogCursor] = useState(0);
  /** Where a selection started, as a position among all lines in view (oldest is 0). */
  const [logAnchor, setLogAnchor] = useState<number | null>(null);
  /** Visual mode (V): the selection grows with plain arrows until it's copied or cancelled. */
  const [visual, setVisual] = useState(false);
  /** Text searched for in the logs; matches stay highlighted until Esc. */
  const [search, setSearch] = useState("");
  const [searchTyping, setSearchTyping] = useState(false);
  /** A line to highlight once the scroll that brings it on screen has rendered. */
  const [jumpTarget, setJumpTarget] = useState<number | null>(null);
  const [stopping, setStopping] = useState(false);
  const [confirm, setConfirm] = useState<Confirm | null>(null);
  const [prompt, setPrompt] = useState<Prompt | null>(null);
  const lastClick = useRef({ key: "", at: 0 });
  const terminalFocus = useTerminalFocus();
  /** When each app last started, to tell a slow start worth a notification from a quick one. */
  const startedAt = useRef(new Map<string, number>());

  const { view } = config;
  const activeFocus: Pane = view.sidebar ? focus : "logs";
  const runningApps = project.apps.filter((a) => isActive(runner.state(a.id)));
  const hidden = useMemo(() => new Set(config.hidden), [config]);

  const updateConfig = (change: (c: DevxConfig) => DevxConfig): Promise<void> => {
    const next = change(configRef.current);
    configRef.current = next;
    setConfig(next);
    // Writes are chained so a slow earlier write can't land after, and overwrite, a later one.
    saving.current = saving.current.then(() => saveConfig(project.root, next)).catch(() => undefined);
    return saving.current;
  };
  const setView = (change: Partial<ViewSettings>) => updateConfig((c) => ({ ...c, view: { ...c.view, ...change } }));

  const items = buildItems(project.apps, config, {
    filter,
    showHidden,
    expanded,
    stateOf: (a) => runner.state(a.id),
    only: view.runningOnly ? (a) => { const s = runner.state(a.id); return !!s && s.status !== "stopped"; } : null,
  });
  const selectable = items.filter((i): i is Selectable => i.type !== "header");
  const selectedIndex = Math.max(selectable.findIndex((i) => keyOf(i) === selectedKey), 0);
  const selected = selectable[selectedIndex];
  const targets = appsOf(selected);

  const colours = useMemo(
    () => new Map(project.apps.map((a, i) => [a.id, COLOURS[i % COLOURS.length]!])),
    [project],
  );

  const bodyHeight = Math.max(rows - 1, 5);
  const listHeight = bodyHeight - 3;
  const logHeight = bodyHeight - 3;
  const viewIds: ReadonlySet<string> = combined
    ? pinned.size > 0 ? pinned : new Set(project.apps.map((a) => a.id))
    : new Set(targets.map((a) => a.id));
  // Exact widths, because a flex column grows to fit its longest line and would push past the border
  // instead of truncating. Each pane loses 2 columns to its border, 1 to padding and 1 to the scrollbar.
  const maxSidebarWidth = Math.max(columns - MIN_LOG_WIDTH, MIN_SIDEBAR_WIDTH);
  const sidebarWidth = Math.min(Math.max(view.sidebarWidth, MIN_SIDEBAR_WIDTH), maxSidebarWidth);
  const listWidth = sidebarWidth - 4;
  const logWidth = Math.max(columns - (view.sidebar ? sidebarWidth : 0) - 4, 10);
  const multiApp = viewIds.size > 1;
  const tagOf = (appId: string) => (multiApp ? `[${shortName(appId).slice(0, 16)}] ` : "");

  // Every line takes at least one row, so a pane's height in lines is always enough to fill it.
  const fetched = logs.tail(viewIds, level, logHeight, offset);
  const total = fetched.total;
  const { lines, rows: lineRows } = fitToHeight(
    fetched.lines,
    (line) => (view.wrap ? rowsOf(tagOf(line.appId) + line.text, logWidth) : 1),
    logHeight,
  );
  const maxOffset = Math.max(total - lines.length, 0);
  const cursorRow = Math.min(logCursor, Math.max(lines.length - 1, 0));
  const cursorLine = lines[lines.length - 1 - cursorRow];
  // Positions among all lines in view, so a selection holds while it scrolls and new lines arrive.
  const firstOnScreen = total - offset - lines.length;
  const cursorIndex = firstOnScreen + lines.length - 1 - cursorRow;
  const selection = logAnchor === null ? null : { from: Math.min(logAnchor, cursorIndex), to: Math.max(logAnchor, cursorIndex) };
  const isHighlighted = (i: number) =>
    selection ? firstOnScreen + i >= selection.from && firstOnScreen + i <= selection.to : lines[i] === cursorLine;
  const clearSelection = () => {
    setLogAnchor(null);
    setVisual(false);
  };
  const resetLogCursor = () => {
    setLogCursor(0);
    clearSelection();
  };

  // Positions among all lines in view, like the selection; recomputed only when the view or its lines change.
  const viewKey = [...viewIds].join("|");
  const matches = useMemo(
    () => (search ? findMatches(logs.tail(viewIds, level, Number.MAX_SAFE_INTEGER, 0).lines, search) : []),
    [search, viewKey, level, logs.version],
  );
  const lastOnScreen = firstOnScreen + lines.length - 1;
  /**
   * Highlights line `index` the way less and vim do: no scrolling when it's already on screen,
   * otherwise scrolled to the middle of the pane so there's context on both sides.
   */
  const jumpTo = (index: number) => {
    clearSelection();
    if (index >= firstOnScreen && index <= lastOnScreen) return setLogCursor(lastOnScreen - index);
    setOffset(Math.min(Math.max(total - 1 - index - Math.floor(logHeight / 2), 0), Math.max(total - 1, 0)));
    setJumpTarget(index);
  };
  // Where a line lands after scrolling depends on how the lines in between wrap, so the highlight
  // is placed once the new screen has rendered.
  useEffect(() => {
    if (jumpTarget === null) return;
    if (jumpTarget >= firstOnScreen && jumpTarget <= lastOnScreen) {
      setLogCursor(lastOnScreen - jumpTarget);
      setJumpTarget(null);
    } else {
      // Wrapped newer lines pushed it off the top: put it at the bottom instead, where it always fits.
      setOffset(Math.max(total - 1 - jumpTarget, 0));
    }
  });
  const sidebarWindow = visibleWindow(items, selected, listHeight);

  const currentKey = selected ? keyOf(selected) : "";
  useEffect(() => {
    if (!combined) setOffset(0);
    resetLogCursor();
  }, [currentKey]);

  useEffect(() => {
    // Desktop notifications only when you're looking elsewhere; on screen the notice and dots say it already.
    const tellDesktop = (title: string, message: string) => {
      if (!terminalFocus.current && configRef.current.view.notify) notify(title, message);
    };
    const onStart = (app: App) => {
      startedAt.current.set(app.id, Date.now());
      void updateConfig((c) => ({
        ...c,
        usage: { ...c.usage, [app.id]: { lastStarted: Date.now(), starts: (c.usage[app.id]?.starts ?? 0) + 1 } },
      }));
    };
    const onReady = (app: App, url: string | null) => {
      const took = Date.now() - (startedAt.current.get(app.id) ?? Date.now());
      if (took >= SLOW_START_MS) tellDesktop(`${shortName(app.id)} is ready`, `Took ${Math.round(took / 1000)}s${url ? ` · ${url}` : ""}`);
    };
    const onExit = (app: App, code: number | null) => {
      // A restart is about to be announced, and a desktop toast per crash would pile up.
      if (code === 0 || runner.restarts(app)) return;
      showNotice(`${shortName(app.id)} exited with code ${code} · e for errors · m turns on auto-restart`);
      tellDesktop(`${shortName(app.id)} crashed`, `Exited with code ${code}`);
    };
    const onAlreadyRunning = (app: App) => {
      const port = app.port!;
      void findPortOwners([port]).then((owners) => {
        const owner = owners.get(port);
        const holder = owner ? describeOwner(owner) : "another process";
        const hint = owner && (!owner.docker || owner.container) ? " · s stops it" : "";
        showNotice(`${shortName(app.id)} not started: :${port} is held by ${holder}${hint}`);
      });
    };
    const onRestarting = (app: App, attempt: number, delayMs: number) =>
      showNotice(`${shortName(app.id)} crashed · restarting in ${seconds(delayMs)}${attempt > 1 ? ` (crash ${attempt} in a row)` : ""} · s cancels`);
    const onGaveUp = (app: App, crashes: number) => {
      showNotice(`${shortName(app.id)} crashed ${crashes + 1} times in a row · not restarting again · e for errors`);
      tellDesktop(`${shortName(app.id)} keeps crashing`, `Gave up after ${crashes + 1} crashes in a row`);
    };
    const onBlocked = (app: App, reason: string) => {
      showNotice(`${shortName(app.id)} not started: ${reason}`);
      tellDesktop(`${shortName(app.id)} didn't start`, reason);
    };
    runner.on("starting", onStart);
    runner.on("ready", onReady);
    runner.on("exited", onExit);
    runner.on("blocked", onBlocked);
    runner.on("alreadyRunning", onAlreadyRunning);
    runner.on("restarting", onRestarting);
    runner.on("gaveUp", onGaveUp);
    return () => {
      runner.off("restarting", onRestarting);
      runner.off("gaveUp", onGaveUp);
      runner.off("alreadyRunning", onAlreadyRunning);
      runner.off("starting", onStart);
      runner.off("ready", onReady);
      runner.off("exited", onExit);
      runner.off("blocked", onBlocked);
    };
  }, [runner, showNotice]);

  const failedCount = project.apps.filter((a) => {
    const state = runner.state(a.id);
    return state?.status === "blocked" || (state?.status === "exited" && state.code !== 0);
  }).length;
  const tabTitle = ["devx", path.basename(project.root), runningApps.length > 0 && `${runningApps.length} up`, failedCount > 0 && `${failedCount} failed`]
    .filter(Boolean)
    .join(" · ");
  useEffect(() => setTerminalTitle(tabTitle), [tabTitle]);

  const select = (item: Selectable | undefined) => item && setSelectedKey(keyOf(item));
  const moveTo = (index: number) => select(selectable[Math.min(Math.max(index, 0), selectable.length - 1)]);
  const move = (delta: number) => moveTo(selectedIndex + delta);
  /** Positive scrolls back towards older lines. */
  const scroll = (lines: number) => setOffset((o) => Math.min(Math.max(o + lines, 0), maxOffset));
  /** Moves the highlighted log line, positive meaning older, scrolling once it reaches the pane's edge. */
  const moveLogCursor = (by: number) => {
    const room = by > 0 ? lines.length - 1 - cursorRow : cursorRow;
    const within = Math.min(Math.abs(by), room);
    setLogCursor(cursorRow + Math.sign(by) * within);
    if (Math.abs(by) > within) scroll(Math.sign(by) * (Math.abs(by) - within));
  };

  useMouse((event) => {
    const overList = view.sidebar && event.column <= sidebarWidth;
    if (event.type === "wheel") {
      if (overList) move(event.up ? -1 : 1);
      else scroll(event.up ? WHEEL_LINES : -WHEEL_LINES);
      return;
    }

    if (prompt || confirm) return;
    setOverlay(null);
    setFocus(overList ? "list" : "logs");
    if (!overList) {
      const clicked = lineAtRow(lineRows, event.row - FIRST_LOG_ROW);
      if (clicked !== null) {
        setLogCursor(lines.length - 1 - clicked);
        clearSelection();
      }
      return;
    }

    const item = sidebarWindow.rows[event.row - FIRST_LIST_ROW];
    if (!item || item.type === "header") return;
    const key = keyOf(item);
    const now = Date.now();
    const doubleClick = lastClick.current.key === key && now - lastClick.current.at < DOUBLE_CLICK_MS;
    lastClick.current = { key, at: doubleClick ? 0 : now };
    select(item);
    if (doubleClick) void runner.start(appsOf(item));
  });

  const stopAndQuit = () => {
    setConfirm(null);
    setStopping(true);
    const ids = runningApps.map((a) => a.id);
    const saved = ids.length > 0 ? updateConfig((c) => ({ ...c, lastSession: ids })) : Promise.resolve();
    void saved.finally(quit);
  };

  /** Runs `action` straight away for one service, or after a confirmation when it hits a whole preset. */
  const onTargets = (verb: string, action: (apps: App[]) => void) => {
    if (selected?.type !== "preset") return action(targets);
    setConfirm({ message: `${verb} ${plural(targets.length, "service")} in ${selected.name}?`, yes: () => action(targets) });
  };
  const stoppable = (owner: PortOwner) => !owner.docker || !!owner.container;
  /** Asks before stopping whatever holds the app's port, since it's a process devx didn't start. */
  const freePort = (app: App) => {
    const owner = busy.get(app.id);
    const name = shortName(app.id);
    if (!owner) return showNotice(`Couldn't tell which process holds :${app.port}`);
    if (owner.docker && !owner.container) {
      return showNotice(`:${app.port} is forwarded by Docker, but docker ps names no container for it · stop it in Docker Desktop`);
    }
    const holder = describeOwner(owner);
    setConfirm({
      message: `Stop ${holder}, which holds :${app.port} for ${name}?`,
      yes: () => {
        showNotice(`Stopping ${holder}…`);
        void (owner.container ? stopContainer(owner.container.id) : stopProcess(owner.pid)).then((error) => {
          showNotice(error ? `Couldn't stop ${holder}: ${error}` : `Stopped ${holder} · s starts ${name}`);
          recheckBusy();
        });
      },
    });
  };
  /** Saves a switch in the app's .devx.json override as true, or leaves it out when off, dropping an emptied override. */
  const saveSwitch = (app: App, key: "restart" | "watch", on: boolean) =>
    void updateConfig((c) => {
      const { [key]: _, ...rest } = c.overrides[app.id] ?? {};
      const override = on ? { ...rest, [key]: true } : rest;
      const overrides = { ...c.overrides };
      if (Object.keys(override).length > 0) overrides[app.id] = override;
      else delete overrides[app.id];
      return { ...c, overrides };
    });
  /** Flips auto-restart for the app now and saves it in .devx.json overrides, so it lasts. */
  const toggleRestart = (app: App) => {
    const on = !runner.restarts(app);
    runner.setRestart(app, on);
    saveSwitch(app, "restart", on);
    showNotice(on
      ? `Auto-restart on for ${shortName(app.id)} · after a crash it starts again, waiting longer each time · m turns it off`
      : `Auto-restart off for ${shortName(app.id)}`);
  };
  /** Flips dotnet watch for the app, saves it like auto-restart, and restarts the app in the new mode if it's running. */
  const toggleWatch = (app: App) => {
    const name = shortName(app.id);
    if (!app.watchCommand) return showNotice(`${name} has no watch mode · only .NET services run under dotnet watch`);
    const on = !runner.watches(app);
    runner.setWatch(app, on);
    saveSwitch(app, "watch", on);
    const running = isActive(runner.state(app.id));
    if (running) restart([app]);
    showNotice(`${on ? "dotnet watch on" : "dotnet watch off"} for ${name}${running ? " · restarting it" : ""} · m turns it ${on ? "off" : "on"}`);
  };
  /** Hides the app from the list, or brings it back, and saves that in .devx.json. */
  const toggleHidden = (app: App) => {
    const unhide = hidden.has(app.id);
    void updateConfig((c) => ({ ...c, hidden: unhide ? c.hidden.filter((h) => h !== app.id) : [...c.hidden, app.id] }));
    showNotice(unhide ? `Unhid ${shortName(app.id)}` : `Hid ${shortName(app.id)} · . shows hidden services`);
  };
  const stop = (apps: App[]) =>
    apps.filter((a) => isActive(runner.state(a.id)) || runner.restartPending(a.id)).forEach((a) => void runner.stopApp(a));
  const restart = (apps: App[]) => apps.forEach((a) => void runner.stopApp(a).then(() => runner.start([a])));

  const presets = {
    save: (name: string) => {
      const ids = runningApps.map((a) => a.id);
      void updateConfig((c) => ({ ...c, presets: { ...c.presets, [name]: ids } }));
      showNotice(`Saved preset ${name} with ${plural(ids.length, "service")}`);
    },
    create: () => {
      if (runningApps.length === 0) return showNotice("Nothing is running to save as a preset");
      setPrompt({
        label: `New preset from ${plural(runningApps.length, "running service")}: `,
        text: "",
        hint: (name) => (name in config.presets ? "exists; you'll be asked before it's replaced" : null),
        submit: (name) => {
          if (!(name in config.presets)) return presets.save(name);
          setConfirm({ message: `Replace preset ${name}?`, yes: () => presets.save(name) });
        },
      });
    },
    addTo: (app: App) =>
      setPrompt({
        label: `Add ${shortName(app.id)} to preset: `,
        text: "",
        choices: Object.keys(config.presets).filter((name) => !config.presets[name]!.includes(app.id)),
        hint: (name) => {
          if (!name) return "type a name for a new preset";
          if (!(name in config.presets)) return `creates preset ${name}`;
          return config.presets[name]!.includes(app.id) ? "already in it" : null;
        },
        submit: (name) => {
          if (config.presets[name]?.includes(app.id)) return showNotice(`${shortName(app.id)} is already in ${name}`);
          void updateConfig((c) => ({ ...c, presets: { ...c.presets, [name]: [...(c.presets[name] ?? []), app.id] } }));
          showNotice(`Added ${shortName(app.id)} to ${name}`);
        },
      }),
    removeFrom: (preset: string, app: App) => {
      void updateConfig((c) => ({ ...c, presets: { ...c.presets, [preset]: c.presets[preset]!.filter((id) => id !== app.id) } }));
      showNotice(`Removed ${shortName(app.id)} from ${preset} · m adds it back`);
    },
    rename: (from: string) =>
      setPrompt({
        label: `Rename ${from} to: `,
        text: from,
        hint: (name) => (name !== from && name in config.presets ? "that name is taken" : null),
        submit: (name) => {
          if (name === from) return;
          if (name in config.presets) return showNotice(`A preset called ${name} already exists`);
          void updateConfig((c) => ({
            ...c,
            presets: Object.fromEntries(Object.entries(c.presets).map(([n, ids]) => [n === from ? name : n, ids])),
          }));
          setExpanded((e) => (e.has(from) ? new Set([...e].map((n) => (n === from ? name : n))) : e));
          setSelectedKey(`p:${name}`);
          showNotice(`Renamed ${from} to ${name}`);
        },
      }),
    delete: (name: string) =>
      setConfirm({
        message: `Delete preset ${name}?`,
        yes: () => {
          void updateConfig((c) => ({ ...c, presets: Object.fromEntries(Object.entries(c.presets).filter(([n]) => n !== name)) }));
          showNotice(`Deleted preset ${name}`);
        },
      }),
  };

  const viewMenu = [
    { key: "g", label: "group by", value: view.group, run: () => setView({ group: NEXT_GROUP[view.group] }) },
    { key: "t", label: "sort by", value: SORT_NAMES[view.sort], run: () => setView({ sort: NEXT_SORT[view.sort] }) },
    { key: "r", label: "running only", value: onOff(view.runningOnly), run: () => setView({ runningOnly: !view.runningOnly }) },
    { key: "w", label: "wrap log lines", value: onOff(view.wrap), run: () => setView({ wrap: !view.wrap }) },
    { key: "n", label: "desktop notifications", value: onOff(view.notify), run: () => setView({ notify: !view.notify }) },
    { key: ".", label: "hidden services", value: showHidden ? "shown" : "hidden", run: () => setShowHidden((s) => !s) },
    {
      key: "l",
      label: "restore last session",
      value: onOff(config.restoreLastSession),
      run: () => updateConfig((c) => ({ ...c, restoreLastSession: !c.restoreLastSession })),
    },
  ];

  const menuEntries = overlay === "menu"
    ? selectionMenu(
      selected,
      { restarts: (a) => runner.restarts(a), watches: (a) => runner.watches(a), hidden: (a) => hidden.has(a.id), running: runningApps.length },
      {
        toggleRestart,
        toggleWatch,
        toggleHidden,
        addToPreset: presets.addTo,
        removeFromPreset: presets.removeFrom,
        renamePreset: presets.rename,
        deletePreset: presets.delete,
        newPreset: presets.create,
      },
    )
    : [];
  const menuTitle = selected?.type === "preset" ? `★ ${selected.name}` : selected ? shortName(selected.app.id) : "";

  /** Keys that move within the focused pane. Returns true when it handled the key. */
  const navigate = (input: string, key: Key): boolean => {
    const page = (activeFocus === "list" ? listHeight : logHeight) - 1;
    const half = Math.floor(page / 2);
    const inList = activeFocus === "list";
    // Positive steps go up: the previous service in the list, an older line in the logs.
    const line = inList ? (n: number) => move(-n) : moveLogCursor;
    const pageBy = inList ? (n: number) => move(-n) : scroll;

    const extend = key.shift && (key.upArrow || key.downArrow) && !inList;
    // Outside visual mode a plain move in the logs drops the selection; Shift+↑/↓ starts or grows it.
    if (!inList && !visual && (key.upArrow || key.downArrow || input === "k" || input === "j")) {
      setLogAnchor(extend ? logAnchor ?? cursorIndex : null);
    }

    if (extend) moveLogCursor(key.upArrow ? 1 : -1);
    else if (key.upArrow || input === "k") line(1);
    else if (key.downArrow || input === "j") line(-1);
    else if (key.pageUp) pageBy(page);
    else if (key.pageDown) pageBy(-page);
    else if (key.ctrl && input === "u") pageBy(half);
    else if (key.ctrl && input === "d") pageBy(-half);
    else if (key.home || input === "g") {
      if (inList) moveTo(0);
      else {
        setOffset(maxOffset);
        setLogCursor(logHeight);
      }
    } else if (key.end || input === "G") {
      if (inList) moveTo(selectable.length - 1);
      else {
        setOffset(0);
        setLogCursor(0);
      }
    }
    else if (key.tab) {
      if (view.sidebar) focusPane(inList ? "logs" : "list");
    } else if (key.rightArrow || input === "l") {
      if (inList) takeStep(stepRight(selected));
    } else if (key.leftArrow || input === "h") {
      if (!inList) {
        if (view.sidebar) focusPane("list");
      } else takeStep(stepLeft(selected));
    } else return false;
    return true;
  };

  const focusPane = (pane: Pane) => {
    clearSelection();
    setFocus(pane);
  };
  const takeStep = (step: TreeStep) => {
    switch (step.type) {
      case "expand": return setExpanded((e) => new Set(e).add(step.preset));
      case "collapse": return setExpanded((e) => new Set([...e].filter((n) => n !== step.preset)));
      case "select": return setSelectedKey(step.key);
      case "focusLogs": return focusPane("logs");
    }
  };

  /** Single-key commands on the main screen. */
  const command = (input: string) => {
    const app = selected && selected.type !== "preset" ? selected.app : null;
    switch (input) {
      case "q":
        if (runningApps.length === 0) return stopAndQuit();
        return setConfirm({ message: `Stop ${plural(runningApps.length, "running service")} and quit?`, yes: stopAndQuit, yesKey: "q" });
      case "s": {
        const running = (a: App) => isActive(runner.state(a.id)) || runner.restartPending(a.id);
        switch (startOrStop(selected, running, (a) => busy.has(a.id))) {
          case "stop":
            if (selected?.type !== "preset") return stop(targets);
            return setConfirm({
              message: `Stop ${plural(targets.filter(running).length, "running service")} in ${selected.name}?`,
              yes: () => stop(targets),
            });
          case "freePort": return freePort(app!);
          case "start": return void runner.start(targets);
        }
        return;
      }
      case "r": return onTargets("Restart", restart);
      case "o": {
        if (!app) return showNotice("Select a service to open");
        const url = urlOf(app, runner);
        if (!url) return showNotice(`No URL known for ${shortName(app.id)}`);
        void open(url);
        return showNotice(`Opening ${url}`);
      }
      case "p": return setPinned((p) => togglePins(p, targets));
      case "m":
        if (!selected) return showNotice("Select a service or preset first");
        return setOverlay("menu");
      case "c":
        setCombined((c) => !c);
        resetLogCursor();
        return setOffset(0);
      case "e":
        setLevel((l) => NEXT_LEVEL[l]);
        resetLogCursor();
        return setOffset(0);
      case "[":
      case "]": {
        if (!view.sidebar) return showNotice("z shows the list first");
        const width = Math.min(Math.max(sidebarWidth + (input === "]" ? SIDEBAR_STEP : -SIDEBAR_STEP), MIN_SIDEBAR_WIDTH), maxSidebarWidth);
        if (width === sidebarWidth) return showNotice(input === "]" ? "The list is as wide as it goes" : "The list is as narrow as it goes");
        return void setView({ sidebarWidth: width });
      }
      case "z": {
        const showing = !view.sidebar;
        void setView({ sidebar: showing });
        return setFocus(showing ? "list" : "logs");
      }
      case "V":
        if (visual) return clearSelection();
        setFocus("logs");
        setLogAnchor(cursorIndex);
        return setVisual(true);
      case "y":
      case "Y": {
        // With the logs focused, y copies the selection or highlighted line; otherwise, and with Y, the whole screen.
        const inLogs = input === "y" && activeFocus === "logs";
        const chosen = inLogs && selection
          ? logs.tail(viewIds, level, Number.MAX_SAFE_INTEGER, 0).lines.slice(selection.from, selection.to + 1)
          : inLogs && cursorLine ? [cursorLine] : lines;
        if (chosen.length === 0) return showNotice("No log lines on screen to copy");
        // Like vim and tmux, copying ends the selection.
        clearSelection();
        copyToClipboard(plainText(chosen, multiApp, shortName))
          .then(() => showNotice(`Copied ${plural(chosen.length, "line")}`))
          .catch((error: Error) => showNotice(`Couldn't copy: ${error.message}`));
        return;
      }
      case "w":
        void setView({ wrap: !view.wrap });
        return showNotice(view.wrap ? "Long log lines are cut off at the edge" : "Long log lines wrap onto the next rows");
      case "L": {
        const all = logs.tail(viewIds, level, Number.MAX_SAFE_INTEGER, 0).lines;
        if (all.length === 0) return showNotice("No log lines to open");
        const title = combined ? "combined" : selected?.type === "preset" ? selected.name : selected ? shortName(selected.app.id) : "logs";
        openInEditor(plainText(all, viewIds.size > 1, shortName), title)
          .then((file) => showNotice(`Opened ${plural(all.length, "line")} from ${file}`))
          .catch((error: Error) => showNotice(`Couldn't open the logs: ${error.message}`));
        return;
      }
      case "v": return setOverlay("view");
      case "?": return setOverlay("help");
      case "/":
        // The focused pane decides: the list filters, the logs search.
        if (activeFocus === "list") return setFiltering(true);
        setSearch("");
        return setSearchTyping(true);
      case ".":
        setShowHidden((s) => !s);
        return showNotice(showHidden ? "Hidden services are out of the list" : `Showing ${plural(hidden.size, "hidden service")} · m unhides one`);
    }
  };

  /** Everything the palette offers: actions on each service and preset, then the single-key commands by name. */
  const paletteCommands = (): PaletteCommand[] => {
    const show = (app: App) => {
      setFilter("");
      if (hidden.has(app.id)) setShowHidden(true);
      setSelectedKey(app.id);
      setFocus("logs");
    };
    const services = project.apps.flatMap((app): PaletteCommand[] => {
      const name = shortName(app.id);
      const url = urlOf(app, runner);
      const showCommand = { label: `Show ${name}`, hint: "select it and focus its logs", run: () => show(app) };
      const restartCommand = {
        label: `${runner.restarts(app) ? "Turn off" : "Turn on"} auto-restart for ${name}`,
        hint: "m",
        run: () => toggleRestart(app),
      };
      const hideCommand = { label: `${hidden.has(app.id) ? "Unhide" : "Hide"} ${name}`, hint: "m", run: () => toggleHidden(app) };
      const watchCommand = app.watchCommand
        ? [{ label: `${runner.watches(app) ? "Turn off" : "Turn on"} dotnet watch for ${name}`, hint: "m", run: () => toggleWatch(app) }]
        : [];
      if (!isActive(runner.state(app.id))) {
        const owner = busy.get(app.id);
        const free = owner && stoppable(owner)
          ? [{ label: `Stop ${holderLabel(owner)}, holding :${app.port} for ${name}`, hint: "asks first", run: () => freePort(app) }]
          : [];
        return [{ label: `Start ${name}`, hint: "s", run: () => void runner.start([app]) }, ...free, showCommand, restartCommand, ...watchCommand, hideCommand];
      }
      return [
        { label: `Restart ${name}`, run: () => restart([app]) },
        { label: `Stop ${name}`, hint: "s", run: () => stop([app]) },
        ...(url ? [{ label: `Open ${name} in the browser`, hint: url, run: () => void open(url) }] : []),
        showCommand,
        restartCommand,
        ...watchCommand,
        hideCommand,
      ];
    });
    const presetCommands = Object.entries(config.presets).flatMap(([name, ids]): PaletteCommand[] => {
      const apps = ids.flatMap((id) => project.apps.find((a) => a.id === id) ?? []);
      return [
        { label: `Start preset ${name}`, hint: plural(apps.length, "service"), run: () => void runner.start(apps) },
        {
          label: `Stop preset ${name}`,
          hint: plural(apps.length, "service"),
          run: () => setConfirm({ message: `Stop ${plural(apps.length, "service")} in ${name}?`, yes: () => stop(apps) }),
        },
        { label: `Rename preset ${name}`, hint: "m", run: () => presets.rename(name) },
        { label: `Delete preset ${name}`, hint: "m · asks first", run: () => presets.delete(name) },
      ];
    });
    const byKey = (label: string, key: string): PaletteCommand => ({ label, hint: key, run: () => command(key) });
    const actions: PaletteCommand[] = [
      byKey(combined ? "Show the selection's logs" : "Show combined logs", "c"),
      byKey("Cycle the log level", "e"),
      byKey("Copy the log lines on screen", "Y"),
      byKey("Open the logs in VS Code", "L"),
      byKey(view.sidebar ? "Hide the service list" : "Show the service list", "z"),
      byKey("Widen the service list", "]"),
      byKey("Narrow the service list", "["),
      { label: "New preset from everything running", hint: "m", run: presets.create },
      ...viewMenu.map((e) => ({ label: `View: ${e.label}`, hint: `now ${e.value}`, run: () => void e.run() })),
      byKey("Show all keys", "?"),
      byKey("Quit", "q"),
    ];
    return [...actions, ...presetCommands, ...services];
  };
  const paletteLimit = Math.max(logHeight - 1, 3);
  const paletteMatches = overlay === "palette" ? searchCommands(paletteCommands(), paletteQuery, paletteLimit) : [];

  useInput((input, key) => {
    if (key.ctrl && input === "c") return stopAndQuit();

    if (overlay === "palette") {
      if (key.escape) setOverlay(null);
      else if (key.upArrow) setPaletteIndex((i) => Math.max(i - 1, 0));
      else if (key.downArrow) setPaletteIndex((i) => Math.min(i + 1, paletteMatches.length - 1));
      else if (key.return) {
        const chosen = paletteMatches[Math.min(paletteIndex, paletteMatches.length - 1)];
        setOverlay(null);
        chosen?.command.run();
      } else if (key.backspace || key.delete) {
        setPaletteQuery((q) => q.slice(0, -1));
        setPaletteIndex(0);
      } else if (input && !key.ctrl && !key.meta) {
        setPaletteQuery((q) => q + input);
        setPaletteIndex(0);
      }
      return;
    }
    const typing = prompt || confirm || filtering || searchTyping;
    if (!typing && ((key.ctrl && input === "p") || input === ":")) {
      setPaletteQuery("");
      setPaletteIndex(0);
      return setOverlay("palette");
    }

    if (overlay === "help") return setOverlay(null);
    if (overlay === "menu") {
      const entry = menuEntries.find((e) => e.key === input);
      if (entry) {
        setOverlay(null);
        entry.run();
      } else if (key.escape || input === "m" || input === "q") setOverlay(null);
      return;
    }
    if (overlay === "view") {
      const entry = viewMenu.find((e) => e.key === input);
      if (entry) void entry.run();
      else if (key.escape || input === "v" || input === "q") setOverlay(null);
      return;
    }

    if (confirm) {
      const yes = input === "y" || key.return || input === confirm.yesKey;
      setConfirm(null);
      if (yes) confirm.yes();
      return;
    }

    if (prompt) {
      const choices = prompt.choices ?? [];
      const picking = choices.length > 0 && prompt.text === "";
      if (key.escape) setPrompt(null);
      else if (key.return) {
        const text = picking ? choices[prompt.choice ?? 0]! : prompt.text.trim();
        if (!text) return;
        setPrompt(null);
        prompt.submit(text);
      } else if (picking && (key.upArrow || key.downArrow || key.leftArrow || key.rightArrow)) {
        const step = key.upArrow || key.leftArrow ? -1 : 1;
        setPrompt({ ...prompt, choice: ((prompt.choice ?? 0) + step + choices.length) % choices.length });
      } else if (key.backspace || key.delete) setPrompt({ ...prompt, text: prompt.text.slice(0, -1) });
      else if (input && !key.ctrl && !key.meta) setPrompt({ ...prompt, text: prompt.text + input });
      return;
    }

    const clearFilter = () => {
      setFilter("");
      setFiltering(false);
      setSelectedKey(null);
    };

    if (searchTyping) {
      if (key.escape) {
        setSearchTyping(false);
        setSearch("");
      } else if (key.return) {
        setSearchTyping(false);
        const first = matchAtOrBefore(matches, cursorIndex);
        if (first === null) showNotice(`No log lines match "${search}"`);
        else jumpTo(first);
      } else if (key.backspace || key.delete) setSearch((s) => s.slice(0, -1));
      else if (input && !key.ctrl && !key.meta) setSearch((s) => s + input);
      return;
    }

    // While a search is showing, n and N step through matches as in less and vim; otherwise n is a new preset.
    if (search && activeFocus === "logs" && (input === "n" || input === "N")) {
      const next = nextMatch(matches, cursorIndex, input === "N");
      if (next === null) return showNotice(`No log lines match "${search}"`);
      return jumpTo(next);
    }

    if (filtering) {
      if (key.escape) clearFilter();
      else if (key.upArrow) move(-1);
      else if (key.downArrow) move(1);
      else if (key.return) {
        setFiltering(false);
        void runner.start(targets);
      } else if (key.backspace || key.delete) {
        if (filter === "") setFiltering(false);
        else setFilter((f) => f.slice(0, -1));
        setSelectedKey(null);
      } else if (input && !key.ctrl && !key.meta) {
        setFilter((f) => f + input);
        setSelectedKey(null);
      }
      return;
    }

    if (key.escape) {
      if (logAnchor !== null) return clearSelection();
      if (search) return setSearch("");
      return filter ? clearFilter() : undefined;
    }
    if (key.return) return void runner.start(targets);
    if (navigate(input, key)) return;
    command(input);
  });

  const subject = combined
    ? `Combined · ${pinned.size > 0 ? `${pinned.size} pinned` : "all"}`
    : selected?.type === "preset" ? `★ ${selected.name}` : selected ? selected.app.id : "";
  /** Who holds the selected service's port, since the list row has no room to say. */
  const selectedApp = !combined && selected && selected.type !== "preset" ? selected.app : null;
  const holder = selectedApp && !isActive(runner.state(selectedApp.id)) && busy.has(selectedApp.id) ? busy.get(selectedApp.id) ?? null : undefined;
  /** The server's own pid rather than the dotnet run or npm wrapper devx spawned, for attaching a debugger. */
  const selectedState = selectedApp ? runner.state(selectedApp.id) : undefined;
  const servingPort = selectedState?.status === "ready" && selectedState.url ? Number(new URL(selectedState.url).port) || null : null;
  const pid = useListenerPid(servingPort);
  const heldBy = holder === undefined
    ? null
    : `  :${selectedApp!.port} held by ${holder ? describeOwner(holder) : "another process"}${holder && stoppable(holder) ? " · s stops it" : ""}`;
  const listTitle = view.runningOnly ? "Started by devx" : "Services";
  const arrangement = `${view.group === "none" ? "" : `by ${view.group} · `}${SORT_NAMES[view.sort]}`;
  const border = (pane: Pane) => (activeFocus === pane ? "cyan" : "gray");

  return (
    <Box flexDirection="column" width={columns} height={rows}>
      <Box height={bodyHeight}>
        {view.sidebar && (
          <Box flexDirection="column" width={sidebarWidth} borderStyle="round" borderColor={border("list")} paddingLeft={1}>
            {filter || filtering ? (
              <Text wrap="truncate-end">
                <Text color="cyan">{`/ ${filter}${filtering ? "█" : ""}`}</Text>
                <Text dimColor>{` · ${plural(selectable.length, "match", "matches")} · esc clear`}</Text>
              </Text>
            ) : (
              <Text wrap="truncate-end">
                <Text dimColor>{listTitle}</Text>
                <Text color="gray">{` · ${arrangement}`}</Text>
              </Text>
            )}
            <Box height={listHeight}>
              <Box flexDirection="column" width={listWidth} overflow="hidden">
                {sidebarWindow.rows.map((item) => (
                  <SidebarRow
                    key={keyOf(item)}
                    item={item}
                    active={item === selected}
                    runner={runner}
                    logs={logs}
                    busy={busy}
                    pinned={pinned}
                    hidden={hidden}
                  />
                ))}
              </Box>
              <Scrollbar height={listHeight} total={items.length} start={sidebarWindow.start} />
            </Box>
          </Box>
        )}
        <Box flexDirection="column" flexGrow={1} borderStyle="round" borderColor={border("logs")} paddingLeft={1}>
          {overlay === "help" ? (
            <Help />
          ) : overlay === "view" ? (
            <Menu title="View" entries={viewMenu} closeHint="esc or v closes this" />
          ) : overlay === "menu" ? (
            <Menu title={menuTitle} entries={menuEntries} closeHint="a key runs it · esc or m closes this" />
          ) : overlay === "palette" ? (
            <Palette query={paletteQuery} matches={paletteMatches} index={Math.min(paletteIndex, paletteMatches.length - 1)} />
          ) : (
            <>
              <Text bold wrap="truncate-end">
                {subject}
                {pid !== null && servingPort !== null && <Text dimColor>{`  pid ${pid}`}</Text>}
                {selectedApp && runner.restarts(selectedApp) && <Text dimColor>{"  ↻ auto-restart"}</Text>}
                {selectedApp && runner.watches(selectedApp) && <Text dimColor>{"  ◉ dotnet watch"}</Text>}
                {heldBy && <Text color="yellow">{heldBy}</Text>}
                {level !== "info" && <Text color={LEVEL_COLOURS[level]!}>{LEVEL_TITLES[level]}</Text>}
                {offset > 0 && <Text color="yellow">{`  ↑ ${offset} lines back · G or end to follow`}</Text>}
                {search && !searchTyping && (
                  <Text color="cyan">
                    {`  /${search} · ${matches.length === 0 ? "no matches" : `${matches.includes(cursorIndex) ? `${matches.indexOf(cursorIndex) + 1} of ` : ""}${plural(matches.length, "match", "matches")}`} · n N · esc`}
                  </Text>
                )}
              </Text>
              <Box height={logHeight}>
                <Box flexDirection="column" width={logWidth} overflow="hidden">
                  {lines.map((line, i) => (
                    <Text
                      key={i}
                      wrap={view.wrap ? "hard" : "truncate-end"}
                      inverse={activeFocus === "logs" && isHighlighted(i)}
                      {...colourOf(line.level)}
                      dimColor={line.event && line.level === "info"}
                    >
                      {multiApp && <Text color={colours.get(line.appId) ?? "white"}>{tagOf(line.appId)}</Text>}
                      {search
                        ? splitOnMatches(line.text, search).map((part, j) =>
                            part.match ? <Text key={j} color="black" backgroundColor="yellow">{part.text}</Text> : part.text,
                          )
                        : line.text}
                    </Text>
                  ))}
                </Box>
                <Scrollbar height={logHeight} total={total} start={Math.max(total - offset - lines.length, 0)} />
              </Box>
            </>
          )}
        </Box>
      </Box>
      <Footer
        stopping={stopping}
        confirm={confirm}
        prompt={prompt}
        notice={notice}
        filtering={filtering}
        combined={combined}
        selecting={visual ? selection ? selection.to - selection.from + 1 : 1 : null}
        searching={searchTyping ? { text: search, matches: matches.length } : null}
      />
    </Box>
  );
}

const colourOf = (level: Level) => (LEVEL_COLOURS[level] ? { color: LEVEL_COLOURS[level] } : {});

const plural = (count: number, one: string, many = `${one}s`) => `${count} ${count === 1 ? one : many}`;

const onOff = (on: boolean) => (on ? "on" : "off");

/** The URL devx saw the app announce, or its known port on localhost. */
function urlOf(app: App, runner: Runner): string | null {
  const state = runner.state(app.id);
  if (state?.status === "ready" && state.url) return state.url;
  return app.port ? `http://localhost:${app.port}` : null;
}

function togglePins(pinned: ReadonlySet<string>, apps: App[]): ReadonlySet<string> {
  const next = new Set(pinned);
  const allPinned = apps.every((a) => next.has(a.id));
  for (const app of apps) {
    if (allPinned) next.delete(app.id);
    else next.add(app.id);
  }
  return next;
}
