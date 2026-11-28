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

/** The keys used most; ? lists the rest. */
export const FOOTER = "s start/stop · r restart · m menu · / filter · : commands · ? all keys · q quit";

export function Footer(props: {
  stopping: boolean;
  confirm: Confirm | null;
  prompt: Prompt | null;
  notice: string | null;
  filtering: boolean;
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
      {FOOTER}
    </Text>
  );
}

/** Every key, grouped; the section name sits beside its first row so headings cost no rows. */
export const HELP: { section: string; keys: [string, string][] }[] = [
  {
    section: "Move",
    keys: [
      ["↑↓ · j k", "move in the list, or the highlighted log line"],
      ["→ l · ← h", "deeper: open a preset, into logs · back out"],
      ["tab · click · wheel", "switch pane · pick · scroll under the pointer"],
      ["pgup pgdn · ctrl+u/d", "a page · half a page"],
      ["home end · g G", "top · bottom; bottom follows new log lines"],
    ],
  },
  {
    section: "Service",
    keys: [
      ["s · enter", "start or stop · start; yellow ●: free its port"],
      ["r", "restart (asks first for a preset)"],
      ["m", "menu: auto-restart ↻, watch ◉, hide, presets"],
      ["o", "open in browser · from the logs: in VS Code"],
      ["p · c", "pin · combined logs (only pinned ones, if any)"],
    ],
  },
  {
    section: "Logs",
    keys: [
      ["e", "level: all → warnings and errors → errors"],
      ["/ · n N · esc", "filter list, search logs · next match · clear"],
      ["shift+↑↓ · V", "select lines · start a selection, then move"],
      ["y · Y", "copy selected or highlighted lines · screen"],
      ["shift+drag", "the terminal's own text selection"],
    ],
  },
  {
    section: "More",
    keys: [
      [": · ctrl+p", "command palette: every service and action"],
      ["v", "view: group, sort, wrap, hidden, notifications"],
      ["z · [ ]", "hide the list · narrow or widen it"],
      ["q · ctrl+c", "quit (asks if services run) · quit now"],
    ],
  },
];

export function Help() {
  const sectionWidth = Math.max(...HELP.map((h) => h.section.length)) + 2;
  const keyWidth = Math.max(...HELP.flatMap((h) => h.keys.map(([k]) => k.length))) + 2;
  return (
    <Box flexDirection="column">
      {HELP.flatMap(({ section, keys }) =>
        keys.map(([k, what], i) => (
          <Text key={k} wrap="truncate-end">
            <Text bold>{(i === 0 ? section : "").padEnd(sectionWidth)}</Text>
            <Text color="cyan">{k.padEnd(keyWidth)}</Text>
            {what}
          </Text>
        )),
      )}
      <Text dimColor>any key closes this</Text>
    </Box>
  );
}

export type MenuEntry = { key: string; label: string; value?: string };

/** A titled list of one-key choices, with each choice's current state beside it where it has one. */
export function Menu({ title, entries, closeHint }: { title: string; entries: MenuEntry[]; closeHint: string }) {
  const width = Math.max(...entries.map((e) => e.label.length));
  return (
    <Box flexDirection="column">
      <Text bold wrap="truncate-end">{title}</Text>
      {entries.map((e) => (
        <Text key={e.key} wrap="truncate-end">
          <Text color="cyan">{` ${e.key}  `}</Text>
          {e.label.padEnd(width)}  {e.value && <Text color="green">{e.value}</Text>}
        </Text>
      ))}
      <Text dimColor>{"\n" + closeHint}</Text>
    </Box>
  );
}
