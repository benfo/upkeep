import { Command } from "commander";
import { config } from "../core/config.js";

const configCmd = new Command("config").description(
  "Manage devx configuration"
);

configCmd
  .command("get")
  .argument("<key>")
  .action((key) => console.log(config.get(key)));

configCmd
  .command("set")
  .argument("<key>")
  .argument("<value>")
  .action((key, value) => {
    config.set(key, value);
    console.log(`Set ${key} = ${value}`);
  });

configCmd
  .command("list")
  .description("List all configuration")
  .action(() => console.log(JSON.stringify(config.store, null, 2)));

export default configCmd;
