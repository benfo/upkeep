import { readFile } from "node:fs/promises";

/**
 * Reads the loose JSON that tools write: Visual Studio saves launchSettings.json with a UTF-8 BOM,
 * and both it and tsconfig-style files may carry // or /* *\/ comments and trailing commas.
 */
export async function readJson<T>(file: string): Promise<T> {
  const text = (await readFile(file, "utf8")).replace(/^﻿/, "");
  return JSON.parse(stripJsonNoise(text)) as T;
}

function stripJsonNoise(text: string): string {
  let out = "";
  let inString = false;
  for (let i = 0; i < text.length; i++) {
    const ch = text[i]!;
    if (inString) {
      out += ch;
      if (ch === "\\") out += text[++i] ?? "";
      else if (ch === '"') inString = false;
    } else if (ch === '"') {
      inString = true;
      out += ch;
    } else if (ch === "/" && text[i + 1] === "/") {
      while (i < text.length && text[i] !== "\n") i++;
      out += "\n";
    } else if (ch === "/" && text[i + 1] === "*") {
      i = text.indexOf("*/", i + 2);
      if (i === -1) break;
      i++;
    } else {
      out += ch;
    }
  }
  return out.replace(/,(\s*[}\]])/g, "$1");
}
