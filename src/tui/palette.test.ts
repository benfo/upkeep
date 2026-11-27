import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { searchCommands, type PaletteCommand } from "./palette.js";

const command = (label: string): PaletteCommand => ({ label, run: () => {} });
const commands = ["Start Platform.Api.RS", "Restart Platform.Api.RS", "Stop Platform.Dashboard", "Wrap long log lines"].map(command);

describe("searchCommands", () => {
  it("lists every command in order when nothing is typed", () => {
    assert.deepEqual(searchCommands(commands, "", 10).map((m) => m.command.label), commands.map((c) => c.label));
  });

  it("finds commands from abbreviations", () => {
    const labels = searchCommands(commands, "rest rs", 10).map((m) => m.command.label);
    assert.equal(labels[0], "Restart Platform.Api.RS");
  });

  it("marks the matched characters so they can be highlighted", () => {
    const [match] = searchCommands(commands, "wrap", 10);
    assert.deepEqual(match!.parts.slice(0, 2), [{ text: "W", match: true }, { text: "r", match: true }]);
  });
});
