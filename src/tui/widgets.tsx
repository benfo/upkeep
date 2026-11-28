import { Box, Text } from "ink";

/** A one-column track with a thumb sized and placed by how much of `total` is on screen. Blank when it all fits. */
export function Scrollbar({ height, total, start }: { height: number; total: number; start: number }) {
  if (height <= 0) return null;
  if (total <= height) return <Box width={1} height={height} />;

  const thumb = Math.max(1, Math.round((height * height) / total));
  const top = Math.round(((height - thumb) * start) / (total - height));

  return (
    <Box flexDirection="column" width={1} height={height}>
      {Array.from({ length: height }, (_, i) =>
        i >= top && i < top + thumb ? <Text key={i} color="cyan">┃</Text> : <Text key={i} dimColor>│</Text>,
      )}
    </Box>
  );
}

export type Prompt = {
  label: string;
  text: string;
  submit: (text: string) => void;
  /** Extra context shown after the typed text, such as whether a name already exists. */
  hint?: (text: string) => string | null;
  /** Existing values to pick with ↑↓ while nothing is typed; Enter then submits the highlighted one. */
  choices?: string[];
  choice?: number;
};

/** `yesKey` is accepted alongside y/enter, so pressing q twice quits. */
export type Confirm = { message: string; yes: () => void; yesKey?: string };

export function Footer(props: {
  stopping: boolean;
  confirm: Confirm | null;
  prompt: Prompt | null;
  notice: string | null;
  filtering: boolean;
  combined: boolean;
  /** Lines selected in visual mode, or null outside it. */
  selecting: number | null;
  /** The log search being typed, or null when not typing one. */
  searching: { text: string; matches: number } | null;
}) {
  if (props.stopping) return <Text dimColor>Stopping everything devx started… (Ctrl+C again to force)</Text>;
  if (props.confirm) {
    return <Text color="yellow" wrap="truncate-end">{`${props.confirm.message} y/enter yes · any other key cancels`}</Text>;
  }
  if (props.prompt) {
    const { label, text, choices = [], choice = 0 } = props.prompt;
    const picking = choices.length > 0 && text === "";
    const hint = picking ? null : props.prompt.hint?.(text.trim());
    return (
      <Text wrap="truncate-end">
        <Text color="cyan">{`${label}${text}█`}</Text>
        {picking && choices.map((c, i) => (i === choice ? <Text key={c} inverse>{` ${c} `}</Text> : <Text key={c}>{` ${c} `}</Text>))}
        {hint && <Text color="yellow">{` ${hint}`}</Text>}
        <Text dimColor>{picking ? " · ↑↓ pick · enter ok · or type a new name · esc cancel" : " · enter ok · esc cancel"}</Text>
      </Text>
    );
  }
  if (props.searching) {
    const { text, matches } = props.searching;
    return (
      <Text wrap="truncate-end">
        <Text color="cyan">{`/${text}█`}</Text>
        <Text dimColor>{` · ${text ? `${matches} match${matches === 1 ? "" : "es"} · ` : ""}enter find · esc cancel`}</Text>
      </Text>
    );
  }
  if (props.selecting !== null) {
    return (
      <Text wrap="truncate-end">
        <Text color="black" backgroundColor="cyan">{" VISUAL "}</Text>
        <Text dimColor>{` ${props.selecting} line${props.selecting === 1 ? "" : "s"} · ↑↓ j k pgup pgdn extend · y copy · esc cancel`}</Text>
      </Text>
    );
  }
  if (props.notice) return <Text color="green" wrap="truncate-end">{props.notice}</Text>;
  if (props.filtering) return <Text dimColor>type to filter · ↑↓ move · enter start · esc clear</Text>;

  return (
    <Text dimColor wrap="truncate-end">
      {`: commands · tab focus · ←→ in/out · s start/stop · r restart · o open · c ${props.combined ? "selected" : "combined"} · e level · v view · / filter · ? keys · q quit`}
    </Text>
  );
}

const KEYS: [string, string][] = [
  [": · ctrl+p", "command palette: search every service and action by name"],
  ["tab · click", "switch focus between the list and the logs"],
  ["→ · l", "go deeper: expand a preset, enter it, then on into the service's logs"],
  ["← · h", "back out: from the logs to the list, collapse a preset, member to its preset"],
  ["↑↓ · j k · click", "move in the list, or move the highlighted log line"],
  ["pgup pgdn · ctrl+u/d", "a page · half a page in the focused pane"],
  ["home end · g G", "top · bottom; in the logs, bottom follows new output"],
  ["wheel", "scroll whichever pane is under the pointer"],
  ["enter · double-click", "start the selected service or preset"],
  ["s · r", "start or stop · restart (stopping or restarting a whole preset asks first); s also cancels a pending ↻ restart"],
  ["s on a yellow ●", "stop the process or container holding its port (asks first; the log title names it)"],
  ["o", "open the selected service in the browser"],
  ["p", "pin a service; combined logs show only pinned ones"],
  ["n", "new preset from everything running"],
  ["a", "add the selected service to a preset"],
  ["d", "delete a preset (asks first), or remove a service from it"],
  ["R", "rename the selected preset"],
  ["c", "combined logs or the selection's logs"],
  ["e", "log level: all → warnings and errors → errors only"],
  ["shift+↑↓ · V", "select log lines from the highlighted one · or start a selection, then move"],
  ["y · Y", "copy the selected or highlighted log lines (logs focused) · every line on screen"],
  ["L", "open all the lines in view in VS Code"],
  ["w", "wrap long log lines instead of cutting them off"],
  ["shift+drag", "select text with the mouse (the terminal's own selection)"],
  ["z", "hide the list so the logs fill the screen"],
  ["[ · ]", "narrow · widen the list"],
  ["v", "view menu: grouping, sorting, running only, hidden, restore"],
  [". · H", "show hidden services · hide or unhide the selected one"],
  ["A", "auto-restart the selected service after a crash, on or off (↻ in the list)"],
  ["W", "run the selected .NET service under dotnet watch, on or off (◉ in the list); restarts it if running"],
  ["/ · esc", "filter the list, or search the logs when they're focused · clear"],
  ["n · N", "with a log search showing: next older · next newer match"],
  ["q · ctrl+c", "quit (asks if services run) · quit now, twice to force"],
];

export function Help() {
  const width = Math.max(...KEYS.map(([k]) => k.length));
  return (
    <Box flexDirection="column">
      {KEYS.map(([keys, what]) => (
        <Text key={keys} wrap="truncate-end">
          <Text color="cyan">{keys.padEnd(width)}</Text>  {what}
        </Text>
      ))}
      <Text dimColor>{"\nany key closes this"}</Text>
    </Box>
  );
}

export type MenuEntry = { key: string; label: string; value: string };

/** The view settings, each changed by one key while the menu stays open. */
export function ViewMenu({ entries }: { entries: MenuEntry[] }) {
  const width = Math.max(...entries.map((e) => e.label.length));
  return (
    <Box flexDirection="column">
      <Text bold>View</Text>
      {entries.map((e) => (
        <Text key={e.key} wrap="truncate-end">
          <Text color="cyan">{` ${e.key}  `}</Text>
          {e.label.padEnd(width)}  <Text color="green">{e.value}</Text>
        </Text>
      ))}
      <Text dimColor>{"\nesc or v closes this"}</Text>
    </Box>
  );
}
