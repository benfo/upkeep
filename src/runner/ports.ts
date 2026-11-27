import { connect } from "node:net";
import { setTimeout as sleep } from "node:timers/promises";

export function isPortOpen(port: number): Promise<boolean> {
  return new Promise((resolve) => {
    const socket = connect({ port, host: "127.0.0.1" });
    const done = (open: boolean) => {
      socket.destroy();
      resolve(open);
    };
    socket.once("connect", () => done(true));
    socket.once("error", () => done(false));
    socket.setTimeout(500, () => done(false));
  });
}

/** Polls until the port answers. Resolves false if `cancelled` reports true first. */
export async function waitForPort(port: number, cancelled: () => boolean): Promise<boolean> {
  while (!cancelled()) {
    if (await isPortOpen(port)) return true;
    await sleep(500);
  }
  return false;
}
