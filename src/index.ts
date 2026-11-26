#!/usr/bin/env node

import { Command } from "commander";
import configCmd from "./commands/config.js";
import openCmd from "./commands/open.js";

const program = new Command()
  .name("devx")
  .description("DealX developer CLI")
  .version("0.1.0")
  .enablePositionalOptions()
  .showSuggestionAfterError(true)
  .showHelpAfterError()
  .configureOutput({
    // keep errors clean for scripts/CI
    outputError: (str, write) => write(str),
  });

program.addCommand(configCmd);
program.addCommand(openCmd);

program.parseAsync(process.argv);
