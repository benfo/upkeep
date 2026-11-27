import notifier from "node-notifier";

/** Windows Terminal's app id, so toasts carry its name and icon instead of SnoreToast's. */
const WINDOWS_TERMINAL_APP_ID = "Microsoft.WindowsTerminal_8wekyb3d8bbwe!App";

/** A desktop notification. Failures are ignored: a missing toast must never disturb the services. */
export function notify(title: string, message: string): void {
  try {
    notifier.notify(
      {
        title,
        message,
        sound: false,
        ...(process.platform === "win32" && process.env.WT_SESSION && { appID: WINDOWS_TERMINAL_APP_ID }),
      },
      () => undefined,
    );
  } catch {
    // Notifications are a nicety; nothing to do when the platform can't show one.
  }
}

/** The terminal tab's title, set with the xterm OSC 0 sequence that Windows Terminal and others follow. */
export function setTerminalTitle(title: string): void {
  process.stdout.write(`\x1b]0;${title}\x07`);
}
