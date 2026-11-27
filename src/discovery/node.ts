import path from "node:path";
import { readJson } from "../json.js";
import type { App } from "../types.js";

const SCRIPTS = ["dev", "start"] as const;

const LOCKFILES: [string, string][] = [
  ["pnpm-lock.yaml", "pnpm"],
  ["yarn.lock", "yarn"],
  ["bun.lock", "bun"],
  ["bun.lockb", "bun"],
  ["package-lock.json", "npm"],
];

export async function discoverNode(root: string, files: string[]): Promise<App[]> {
  const fileSet = new Set(files);
  const manifests = files.filter((f) => f === "package.json" || f.endsWith("/package.json"));
  const apps = await Promise.all(manifests.map((m) => toApp(root, m, fileSet)));
  return apps.filter((a): a is App => a !== null);
}

async function toApp(root: string, manifest: string, files: Set<string>): Promise<App | null> {
  let pkg: { name?: string; scripts?: Record<string, string> };
  try {
    pkg = await readJson(path.join(root, manifest));
  } catch {
    return null;
  }

  const script = SCRIPTS.find((s) => pkg.scripts?.[s]);
  if (!script) return null;

  const dir = path.posix.dirname(manifest);
  const name = pkg.name ?? (dir === "." ? path.basename(root) : dir);
  const command = [packageManager(dir, files), "run", script];

  return {
    id: `node:${name}`,
    kind: "node",
    name,
    source: manifest,
    cwd: path.join(root, dir),
    port: null,
    command,
    watchCommand: null,
  };
}

/** The nearest lockfile at or above the package decides; npm when there is none. */
function packageManager(dir: string, files: Set<string>): string {
  for (let current = dir; ; current = path.posix.dirname(current)) {
    const prefix = current === "." ? "" : `${current}/`;
    const match = LOCKFILES.find(([lockfile]) => files.has(prefix + lockfile));
    if (match) return match[1];
    if (current === ".") return "npm";
  }
}
