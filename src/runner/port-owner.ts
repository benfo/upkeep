import { execa } from "execa";

export type Container = { id: string; name: string };

export type PortOwner = {
  pid: number;
  name: string;
  /** Docker's port forwarder: stopping it would take Docker down, so the container has to be stopped instead. */
  docker: boolean;
  /** The container publishing the port, when Docker holds it and says which. */
  container?: Container;
};

/** Process names that forward a published container port rather than serve it themselves. */
const DOCKER_PROCESSES = /^(com\.docker\.\w+|docker-proxy|dockerd|vpnkit|wslrelay|Docker Desktop|rootlessport)(\.exe)?$/i;

/** The pid listening on each port in `netstat -ano -p TCP` output, as Windows prints it. */
export function pidsFromNetstat(output: string, ports: number[]): Map<number, number> {
  const wanted = new Set(ports);
  const pids = new Map<number, number>();
  for (const line of output.split(/\r?\n/)) {
    const [proto, local, , state, pid] = line.trim().split(/\s+/);
    const port = Number(local?.slice(local.lastIndexOf(":") + 1));
    if (proto === "TCP" && state === "LISTENING" && wanted.has(port) && !pids.has(port)) pids.set(port, Number(pid));
  }
  return pids;
}

/** The image name in `tasklist /FO CSV /NH` output: "dotnet.exe","1234",… */
export function nameFromTasklist(output: string): string | null {
  return /^"([^"]+)"/m.exec(output)?.[1] ?? null;
}

/** The first process in `lsof -F pc` output, whose lines are p<pid> then c<command>. */
export function ownerFromLsof(output: string): { pid: number; name: string } | null {
  const pid = /^p(\d+)$/m.exec(output)?.[1];
  const name = /^c(.+)$/m.exec(output)?.[1];
  return pid && name ? { pid: Number(pid), name } : null;
}

/** Which container publishes each host port, from `docker ps` with the ID, Names and Ports fields joined by tabs. */
export function containersFromDockerPs(output: string): Map<number, Container> {
  const byPort = new Map<number, Container>();
  for (const line of output.split(/\r?\n/)) {
    const [id, name, ports = ""] = line.split("\t");
    if (!id || !name) continue;
    // "0.0.0.0:3000->3000/tcp, [::]:3000->3000/tcp, 80/tcp": the host port sits before the arrow.
    for (const [, port] of ports.matchAll(/:(\d+)->/g)) byPort.set(Number(port), { id, name });
  }
  return byPort;
}

export const portOwner = (pid: number, name: string): PortOwner => ({ pid, name, docker: DOCKER_PROCESSES.test(name) });

/** The process listening on each of `ports`. Ports nothing listens on, or that the platform's tools can't place, are left out. */
export async function findPortOwners(ports: number[]): Promise<Map<number, PortOwner>> {
  const owners = new Map<number, PortOwner>();
  if (ports.length === 0) return owners;

  if (process.platform === "win32") {
    const netstat = await execa("netstat", ["-ano", "-p", "TCP"], { reject: false });
    const pids = pidsFromNetstat(String(netstat.stdout ?? ""), ports);
    const names = new Map<number, string>();
    for (const pid of new Set(pids.values())) {
      const tasklist = await execa("tasklist", ["/FI", `PID eq ${pid}`, "/FO", "CSV", "/NH"], { reject: false });
      names.set(pid, nameFromTasklist(String(tasklist.stdout ?? "")) ?? "unknown");
    }
    for (const [port, pid] of pids) owners.set(port, portOwner(pid, names.get(pid)!));
  } else {
    await Promise.all(ports.map(async (port) => {
      const lsof = await execa("lsof", ["-nP", `-iTCP:${port}`, "-sTCP:LISTEN", "-F", "pc"], { reject: false });
      const found = ownerFromLsof(String(lsof.stdout ?? ""));
      if (found) owners.set(port, portOwner(found.pid, found.name));
    }));
  }

  if ([...owners.values()].some((o) => o.docker)) {
    const ps = await execa("docker", ["ps", "--format", "{{.ID}}\t{{.Names}}\t{{.Ports}}"], { reject: false });
    const containers = containersFromDockerPs(String(ps.stdout ?? ""));
    for (const [port, o] of owners) {
      const container = containers.get(port);
      if (o.docker && container) o.container = container;
    }
  }
  return owners;
}

/** Stops a container by id. Resolves to an error message, or null once it has stopped. */
export async function stopContainer(id: string): Promise<string | null> {
  const result = await execa("docker", ["stop", id], { reject: false, all: true });
  return result.exitCode === 0 ? null : String(result.all ?? "").trim() || `docker stop exited ${result.exitCode}`;
}

/** Stops the process and anything it started. Resolves to an error message, or null once it's gone. */
export async function stopProcess(pid: number): Promise<string | null> {
  if (process.platform === "win32") {
    const result = await execa("taskkill", ["/pid", String(pid), "/T", "/F"], { reject: false });
    return result.exitCode === 0 ? null : String(result.stderr || result.stdout).trim() || `taskkill exited ${result.exitCode}`;
  }
  try {
    process.kill(pid, "SIGTERM");
    return null;
  } catch (error) {
    return (error as Error).message;
  }
}

/** "dotnet.exe pid 1234" or "container db-1" for messages. */
export const describeOwner = (o: PortOwner) =>
  o.container ? `container ${o.container.name}` : o.docker ? `a Docker container (via ${o.name})` : `${o.name} pid ${o.pid}`;
