import wrapAnsi from "wrap-ansi";

/** Rows a line takes when hard-wrapped at `width`, matching Ink's `wrap="hard"` (same library, same options). */
export function rowsOf(text: string, width: number): number {
  return wrapAnsi(text, width, { trim: false, hard: true, wordWrap: false }).split("\n").length;
}

/**
 * The newest lines whose rows fit in `height`, keeping at least one so a very long line still shows.
 * `rows` lists how many rows each returned line takes, oldest first, for mapping a click to a line.
 */
export function fitToHeight<T>(lines: T[], rowsOfLine: (line: T) => number, height: number): { lines: T[]; rows: number[] } {
  const kept: T[] = [];
  const rows: number[] = [];
  let used = 0;
  for (let i = lines.length - 1; i >= 0; i--) {
    const needed = rowsOfLine(lines[i]!);
    if (kept.length > 0 && used + needed > height) break;
    kept.unshift(lines[i]!);
    rows.unshift(needed);
    used += needed;
  }
  return { lines: kept, rows };
}

/** Which line a 0-based row within the pane falls on, given each line's row count. */
export function lineAtRow(rows: number[], row: number): number | null {
  let start = 0;
  for (let i = 0; i < rows.length; i++) {
    if (row < start + rows[i]!) return i;
    start += rows[i]!;
  }
  return null;
}
