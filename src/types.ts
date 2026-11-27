export type AppKind = "dotnet" | "node" | "compose" | "custom";

export type App = {
  id: string;
  kind: AppKind;
  name: string;
  /** Repo-relative path of the file the app was found in, or "" for custom entries. */
  source: string;
  cwd: string;
  /** Known up front for .NET and compose; Node apps announce theirs in their output. */
  port: number | null;
  command: string[];
  watchCommand: string[] | null;
};
