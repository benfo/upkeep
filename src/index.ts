#!/usr/bin/env node

import { Command } from "commander";
import ls from "./commands/ls.js";
import start from "./commands/start.js";

const program = new Command()
  .name("devx")
  .description("Start a project's apps, services and containers from one place")
  .version("0.2.0")
  .showSuggestionAfterError(true)
  .showHelpAfterError()
  .addCommand(ls)
  .addCommand(start);

program.parseAsync(process.argv);
