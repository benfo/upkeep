import { useStdin } from "ink";
import { useCallback, useEffect, useRef, useState } from "react";
import { findPortOwners, type PortOwner } from "../runner/port-owner.js";
import { isPortOpen } from "../runner/ports.js";
import { isActive, type Runner } from "../runner/runner.js";
import type { App } from "../types.js";

/** SGR mouse report: ESC [ < button ; column ; row, then M for press or m for release. */
const MOUSE_EVENT = /\x1b\[<(\d+);(\d+);(\d+)([Mm])/g;
const LEFT_BUTTON = "0";
const WHEEL_UP = "64";
const WHEEL_DOWN = "65";

/** Re-reads a value on a timer, so bursts of log output redraw at most every `ms`. */
export function usePolled<T>(read: () => T, ms: number): T {
  const [value, setValue] = useState(read);
  useEffect(() => {
    const timer = setInterval(() => setValue(read()), ms);
    return () => clearInterval(timer);
  }, []);
  return value;
}

/**
 * Apps devx isn't running whose port answers anyway, with the process holding it where the OS can say.
 * Rechecked every few seconds, or straight away through `recheck`, such as after stopping that process.
 */
export function useBusyPorts(apps: App[], runner: Runner): [ReadonlyMap<string, PortOwner | null>, () => void] {
  const [busy, setBusy] = useState<ReadonlyMap<string, PortOwner | null>>(new Map());
  const check = useRef<() => Promise<void>>(async () => undefined);

  useEffect(() => {
    let live = true;
    check.current = async () => {
      const candidates = apps.filter((a) => a.port && !isActive(runner.state(a.id)));
      const open = await Promise.all(candidates.map((a) => isPortOpen(a.port!)));
      const taken = candidates.filter((_, i) => open[i]);
      const owners = await findPortOwners([...new Set(taken.map((a) => a.port!))]);
      if (live) setBusy(new Map(taken.map((a) => [a.id, owners.get(a.port!) ?? null])));
    };
    void check.current();
    const timer = setInterval(() => void check.current(), 3000);
    return () => {
      live = false;
      clearInterval(timer);
    };
  }, []);
  return [busy, useCallback(() => void check.current(), [])];
}

/**
 * The pid of the process listening on `port`, rechecked every few seconds because dotnet watch and
 * nodemon swap the server process without devx seeing it. Null for no port, or when Docker forwards it.
 */
export function useListenerPid(port: number | null): number | null {
  const [pid, setPid] = useState<number | null>(null);
  useEffect(() => {
    setPid(null);
    if (port === null) return;
    let live = true;
    const check = async () => {
      const owner = (await findPortOwners([port])).get(port);
      if (live) setPid(owner && !owner.docker ? owner.pid : null);
    };
    void check();
    const timer = setInterval(() => void check(), 3000);
    return () => {
      live = false;
      clearInterval(timer);
    };
  }, [port]);
  return pid;
}

export type MouseEvent =
  | { type: "wheel"; up: boolean; column: number; row: number }
  | { type: "click"; column: number; row: number };

/**
 * Ink drops mouse reports before useInput sees them, so this taps stdin directly.
 * Ink reads stdin through 'readable', so a 'data' listener only observes the chunks Ink pulls.
 * Columns and rows are 1-based screen cells.
 */
export function useMouse(onEvent: (event: MouseEvent) => void): void {
  const { stdin } = useStdin();
  const handler = useRef(onEvent);
  handler.current = onEvent;

  useEffect(() => {
    const listener = (chunk: Buffer | string) => {
      for (const [, button, column, row, final] of String(chunk).matchAll(MOUSE_EVENT)) {
        const position = { column: Number(column), row: Number(row) };
        if (button === WHEEL_UP || button === WHEEL_DOWN) handler.current({ type: "wheel", up: button === WHEEL_UP, ...position });
        else if (button === LEFT_BUTTON && final === "M") handler.current({ type: "click", ...position });
      }
    };
    stdin.on("data", listener);
    return () => {
      stdin.off("data", listener);
    };
  }, [stdin]);
}

/**
 * Whether the terminal window has focus, from the focus reports (ESC [ I and ESC [ O) that runTui turns on.
 * A ref rather than state, because nothing on screen changes with it; it only decides whether to notify.
 */
export function useTerminalFocus(): { readonly current: boolean } {
  const { stdin } = useStdin();
  const focused = useRef(true);

  useEffect(() => {
    const listener = (chunk: Buffer | string) => {
      const text = String(chunk);
      const gained = text.lastIndexOf("\x1b[I");
      const lost = text.lastIndexOf("\x1b[O");
      if (gained !== lost) focused.current = gained > lost;
    };
    stdin.on("data", listener);
    return () => {
      stdin.off("data", listener);
    };
  }, [stdin]);
  return focused;
}

/** A short message for the footer that clears itself after a few seconds. */
export function useNotice(): [string | null, (message: string) => void] {
  const [notice, setNotice] = useState<string | null>(null);
  const timer = useRef<NodeJS.Timeout>(undefined);
  useEffect(() => () => clearTimeout(timer.current), []);

  const show = useCallback((message: string) => {
    clearTimeout(timer.current);
    setNotice(message);
    timer.current = setTimeout(() => setNotice(null), 4000);
  }, []);
  return [notice, show];
}
