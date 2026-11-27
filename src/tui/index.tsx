import { render } from "ink";
import type { Project } from "../discovery/index.js";
import type { Runner } from "../runner/runner.js";
import type { App } from "../types.js";
import { Tui } from "./app.js";
import { LogStore } from "./log-store.js";
import { setTerminalTitle } from "./notify.js";

/** Mouse reports (1000, in SGR form 1006) and focus reports (1004). */
const REPORTS_ON = "\x1b[?1000h\x1b[?1006h\x1b[?1004h";
const REPORTS_OFF = "\x1b[?1000l\x1b[?1006l\x1b[?1004l";

export function runTui(project: Project, runner: Runner, initial: App[]): void {
  const logs = new LogStore(runner);

  let stops = 0;
  const quit = async () => {
    if (++stops > 1) process.exit(130);
    await runner.stop();
    instance.unmount();
    process.exit(0);
  };

  const instance = render(<Tui project={project} runner={runner} logs={logs} quit={() => void quit()} />, {
    alternateScreen: true,
    incrementalRendering: true,
    exitOnCtrlC: false,
    maxFps: 30,
  });

  // Without mouse reporting the terminal turns the wheel into arrow keys, which move the service list.
  // Focus reports tell devx when to send desktop notifications instead of relying on the screen.
  process.stdout.write(REPORTS_ON);
  process.on("exit", () => {
    process.stdout.write(REPORTS_OFF);
    // An empty title hands the tab back to the terminal's own naming.
    setTerminalTitle("");
  });

  void runner.start(initial);
}
