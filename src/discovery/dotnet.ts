import { readFile } from "node:fs/promises";
import path from "node:path";
import { readJson } from "../json.js";
import type { App } from "../types.js";

type LaunchProfile = { commandName?: string; applicationUrl?: string };

export async function discoverDotnet(root: string, files: string[]): Promise<App[]> {
  const projects = files.filter((f) => f.endsWith(".csproj"));
  const apps = await Promise.all(projects.map((p) => toApp(root, p)));
  return apps.filter((a): a is App => a !== null);
}

async function toApp(root: string, csproj: string): Promise<App | null> {
  const xml = await readFile(path.join(root, csproj), "utf8");
  if (!/Sdk="Microsoft\.NET\.Sdk\.Web"/.test(xml)) return null;

  const dir = path.posix.dirname(csproj);
  const name = path.posix.basename(csproj, ".csproj");
  const profile = await firstHttpProfile(path.join(root, dir, "Properties", "launchSettings.json"));
  const profileArgs = profile ? ["--launch-profile", profile.name] : [];

  return {
    id: `dotnet:${name}`,
    kind: "dotnet",
    name,
    source: csproj,
    cwd: path.join(root, dir),
    port: profile?.port ?? null,
    command: ["dotnet", "run", "--project", path.join(root, csproj), ...profileArgs],
    watchCommand: ["dotnet", "watch", "--project", path.join(root, csproj), "run", ...profileArgs],
  };
}

async function firstHttpProfile(file: string): Promise<{ name: string; port: number | null } | null> {
  let profiles: Record<string, LaunchProfile>;
  try {
    profiles = (await readJson<{ profiles?: Record<string, LaunchProfile> }>(file)).profiles ?? {};
  } catch {
    return null;
  }

  for (const [name, profile] of Object.entries(profiles)) {
    if (profile.commandName !== "Project") continue;
    const url = profile.applicationUrl?.split(";").find((u) => u.startsWith("http://"))
      ?? profile.applicationUrl?.split(";")[0];
    return { name, port: url ? portOf(url) : null };
  }
  return null;
}

function portOf(url: string): number | null {
  try {
    const parsed = new URL(url);
    return parsed.port ? Number(parsed.port) : null;
  } catch {
    return null;
  }
}
