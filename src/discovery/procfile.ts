import { readFile } from "node:fs/promises";
import path from "node:path";
import type { App } from "../types.js";

/** Procfile, plus variants such as Procfile.dev that foreman and overmind accept with -f. */
const PROCFILE = /(^|\/)Procfile(\.[^/]+)?$/;
/** `name: command`, the only line format a Procfile has. */
const LINE = /^([A-Za-z0-9_-]+):\s*(.+)$/;
const EXPLICIT_PORT = /(?:--port[= ]|-p |\bPORT=)(\d+)/;
const USES_PORT = /\$\{?PORT\}?/;
/** foreman gives each line a port from 5000 in steps of 100 when it reads $PORT. */
const FIRST_PORT = 5000;
const PORT_STEP = 100;

export async function discoverProcfile(root: string, files: string[]): Promise<App[]> {
  const procfiles = files.filter((f) => PROCFILE.test(f));
  const apps = await Promise.all(procfiles.map((f) => toApps(root, f)));
  return apps.flat();
}

export function parseProcfile(text: string): { name: string; command: string }[] {
  return text.split(/\r?\n/).flatMap((line) => {
    const match = LINE.exec(line.trim());
    return match ? [{ name: match[1]!, command: match[2]!.trim() }] : [];
  });
}

async function toApps(root: string, file: string): Promise<App[]> {
  let text: string;
  try {
    text = await readFile(path.join(root, file), "utf8");
  } catch {
    return [];
  }

  const dir = path.posix.dirname(file);
  const variant = path.posix.basename(file).slice("Procfile".length);
  const scope = [dir === "." ? "" : dir, variant ? `Procfile${variant}` : ""].filter(Boolean).join(":");

  return parseProcfile(text).map(({ name, command }, index) => ({
    id: `procfile:${scope ? `${scope}:` : ""}${name}`,
    kind: "procfile" as const,
    name,
    source: file,
    cwd: path.join(root, dir),
    port: portOf(command, index),
    command: [command],
    watchCommand: null,
  }));
}

function portOf(command: string, index: number): number | null {
  const explicit = EXPLICIT_PORT.exec(command);
  if (explicit) return Number(explicit[1]);
  return USES_PORT.test(command) ? FIRST_PORT + index * PORT_STEP : null;
}
