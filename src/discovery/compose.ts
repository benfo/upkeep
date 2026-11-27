import { readFile } from "node:fs/promises";
import path from "node:path";
import { parse } from "yaml";
import type { App } from "../types.js";

const COMPOSE_FILE = /(^|\/)(docker-)?compose[^/]*\.ya?ml$/;

type ComposePort = string | number | { published?: string | number };
type ComposeService = { ports?: ComposePort[] };

export async function discoverCompose(root: string, files: string[]): Promise<App[]> {
  const composeFiles = files.filter((f) => COMPOSE_FILE.test(f));
  const apps = await Promise.all(composeFiles.map((f) => toApps(root, f)));
  return apps.flat();
}

async function toApps(root: string, file: string): Promise<App[]> {
  let services: Record<string, ComposeService>;
  try {
    services = parse(await readFile(path.join(root, file), "utf8"))?.services ?? {};
  } catch {
    return [];
  }

  const dir = path.posix.dirname(file);
  const composeArgs = ["docker", "compose", "-f", path.join(root, file)];

  return Object.entries(services).map(([service, definition]) => ({
    id: dir === "." ? `compose:${service}` : `compose:${dir}:${service}`,
    kind: "compose" as const,
    name: service,
    source: file,
    cwd: path.join(root, dir),
    port: publishedPort(definition.ports),
    command: [...composeArgs, "up", "-d", service],
    watchCommand: null,
  }));
}

function publishedPort(ports: ComposePort[] | undefined): number | null {
  for (const port of ports ?? []) {
    if (typeof port === "object") {
      const published = Number(port.published);
      if (Number.isInteger(published)) return published;
      continue;
    }
    // Short syntax: [ip:]host:container[/protocol]; a bare container port publishes nothing fixed.
    const parts = String(port).split("/")[0]!.split(":");
    if (parts.length < 2) continue;
    const host = Number(parts[parts.length - 2]);
    if (Number.isInteger(host)) return host;
  }
  return null;
}
