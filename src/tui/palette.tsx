import { go } from "fuzzysort";
import { Box, Text } from "ink";

export type PaletteCommand = { label: string; hint?: string; run: () => void };

export type PaletteMatch = { command: PaletteCommand; parts: { text: string; match: boolean }[] };

/** Commands matching `query` fuzzily, best first; every command, in order, when the query is empty. */
export function searchCommands(commands: PaletteCommand[], query: string, limit: number): PaletteMatch[] {
  if (!query.trim()) return commands.slice(0, limit).map((command) => ({ command, parts: [{ text: command.label, match: false }] }));

  return go(query, commands, { key: "label", limit, threshold: 0.2 }).map((result) => {
    const parts: { text: string; match: boolean }[] = [];
    let at = 0;
    for (const index of [...result.indexes].sort((a, b) => a - b)) {
      if (index > at) parts.push({ text: result.target.slice(at, index), match: false });
      parts.push({ text: result.target[index]!, match: true });
      at = index + 1;
    }
    if (at < result.target.length) parts.push({ text: result.target.slice(at), match: false });
    return { command: result.obj, parts };
  });
}

export function Palette({ query, matches, index }: { query: string; matches: PaletteMatch[]; index: number }) {
  return (
    <Box flexDirection="column">
      <Text>
        <Text color="cyan">{`: ${query}█`}</Text>
        <Text dimColor>{"  type to search services and actions · ↑↓ pick · enter run · esc close"}</Text>
      </Text>
      {matches.length === 0 && <Text dimColor>{"\nNothing matches"}</Text>}
      {matches.map(({ command, parts }, i) => (
        <Text key={command.label} wrap="truncate-end" inverse={i === index}>
          {i === index ? <Text color="cyan">{"› "}</Text> : "  "}
          {parts.map((part, j) => (part.match ? <Text key={j} bold color="yellow">{part.text}</Text> : part.text))}
          {command.hint && <Text dimColor>{`  ${command.hint}`}</Text>}
        </Text>
      ))}
    </Box>
  );
}
