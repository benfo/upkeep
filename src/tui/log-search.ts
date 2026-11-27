import { stripVTControlCharacters } from "node:util";
import type { LogLine } from "./log-store.js";

/** Positions of the lines whose visible text contains `term`, ignoring case and colour codes. */
export function findMatches(lines: LogLine[], term: string): number[] {
  const needle = term.toLowerCase();
  const found: number[] = [];
  lines.forEach((line, i) => {
    if (stripVTControlCharacters(line.text).toLowerCase().includes(needle)) found.push(i);
  });
  return found;
}

/**
 * The match to jump to from `from`: the closest older one, or with `newer` the closest newer one.
 * Wraps around at either end, like less and vim. `matches` must be in ascending order.
 */
export function nextMatch(matches: number[], from: number, newer: boolean): number | null {
  if (matches.length === 0) return null;
  if (newer) return matches.find((m) => m > from) ?? matches[0]!;
  return matches.findLast((m) => m < from) ?? matches[matches.length - 1]!;
}

/** The match at or before `from`, which is where a fresh search starts. */
export function matchAtOrBefore(matches: number[], from: number): number | null {
  return matches.findLast((m) => m <= from) ?? matches[matches.length - 1] ?? null;
}

/** The line's visible text split into plain runs and matching runs, for highlighting. */
export function splitOnMatches(text: string, term: string): { text: string; match: boolean }[] {
  const plain = stripVTControlCharacters(text);
  const lower = plain.toLowerCase();
  const needle = term.toLowerCase();
  const parts: { text: string; match: boolean }[] = [];
  let at = 0;
  for (let found = lower.indexOf(needle); needle && found !== -1; found = lower.indexOf(needle, at)) {
    if (found > at) parts.push({ text: plain.slice(at, found), match: false });
    parts.push({ text: plain.slice(found, found + needle.length), match: true });
    at = found + needle.length;
  }
  if (at < plain.length) parts.push({ text: plain.slice(at), match: false });
  return parts;
}
