import clipboard from "clipboardy";
import { execa } from "execa";
import { mkdir, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { stripVTControlCharacters } from "node:util";
import open from "open";
import type { LogLine } from "./log-store.js";

/** Log lines as plain text, prefixed with their app when more than one app is in view. */
export function plainText(lines: LogLine[], tagged: boolean, nameOf: (appId: string) => string): string {
  return lines
    .map((l) => `${tagged ? `[${nameOf(l.appId)}] ` : ""}${stripVTControlCharacters(l.text)}`)
    .join("\n");
}

export function copyToClipboard(text: string): Promise<void> {
  return clipboard.write(text);
}

/**
 * Writes the text to a .log file in the temp folder and opens it in VS Code at the last line,
 * or with the system's default app for .log files when `code` isn't on the PATH.
 */
export async function openInEditor(text: string, title: string): Promise<string> {
  const folder = path.join(tmpdir(), "devx-logs");
  await mkdir(folder, { recursive: true });
  const stamp = new Date().toISOString().replace(/[:.]/g, "-");
  const file = path.join(folder, `${title.replace(/[^\w.-]+/g, "_")}-${stamp}.log`);
  await writeFile(file, `${text}\n`);

  const lastLine = text.split("\n").length;
  const code = await execa("code", ["--goto", `${file}:${lastLine}`], { reject: false });
  if (code.exitCode !== 0) await open(file);
  return file;
}
