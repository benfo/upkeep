import { render } from "ink";
import type { Project } from "../discovery/index.js";
import type { Runner } from "../runner/runner.js";
import type { App } from "../types.js";
import { Tui } from "./app.js";
import { LogStore } from "./log-store.js";

const MOUSE_ON = "\x1b[?1000h\x1b[?1006h";
const MOUSE_OFF = "\x1b[?1000l\x1b[?1006l";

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
  process.stdout.write(MOUSE_ON);
  process.on("exit", () => process.stdout.write(MOUSE_OFF));

  void runner.start(initial);
}
