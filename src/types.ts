export type AppKind = "dotnet" | "node" | "compose" | "procfile" | "custom";

/** Display names, in the order kinds are listed. */
export const KIND_LABELS: Record<AppKind, string> = {
  dotnet: ".NET",
  node: "Node",
  compose: "Compose",
  procfile: "Procfile",
  custom: "Custom",
};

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
  /** Ids of apps that must be ready before this one starts; they're started too if they aren't running. */
  dependsOn?: string[];
  /** Start it again after a crash, waiting longer each time. Set with "restart": true in .devx.json overrides. */
  restart?: boolean;
  /** Run the watch command, such as dotnet watch, even without --watch. Set with "watch": true in .devx.json overrides. */
  watch?: boolean;
};
