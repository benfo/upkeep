import { execa } from "execa";
import { readdir } from "node:fs/promises";
import path from "node:path";

const SKIP_DIRS = new Set(["node_modules", "bin", "obj", "dist", ".git"]);

export async function findProjectRoot(cwd: string): Promise<string> {
  const result = await execa("git", ["rev-parse", "--show-toplevel"], { cwd, reject: false });
  return result.exitCode === 0 ? path.resolve(result.stdout.trim()) : cwd;
}

/** Repo-relative file paths with forward slashes. Untracked files count, so new projects show up. */
export async function listFiles(root: string): Promise<string[]> {
  const result = await execa(
    "git",
    ["ls-files", "--cached", "--others", "--exclude-standard"],
    { cwd: root, reject: false },
  );
  if (result.exitCode === 0) return result.stdout.split("\n").filter(Boolean);
  return walk(root, "");
}

async function walk(root: string, dir: string): Promise<string[]> {
  const entries = await readdir(path.join(root, dir), { withFileTypes: true });
  const files: string[] = [];
  for (const entry of entries) {
    const relative = dir ? `${dir}/${entry.name}` : entry.name;
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) files.push(...(await walk(root, relative)));
    } else {
      files.push(relative);
    }
  }
  return files;
}
