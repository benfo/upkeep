import { Command } from "commander";
import openUrl from "open";
import { currentBranch, jiraKeyFromBranch } from "../core/git.js";
import { getConfig } from "../core/config.js";

const openCmd = new Command("open")
  .description("Open current branch's JIRA ticket in the browser")
  .action(async () => {
    const { jiraBaseUrl } = getConfig();
    if (!jiraBaseUrl) {
      openCmd.error(
        "Missing JIRA base URL. Use: devx config set jiraBaseUrl https://your.atlassian.net/browse"
      );
    }

    const branch = await currentBranch();
    const key = jiraKeyFromBranch(branch);
    if (!key)
      openCmd.error(
        `No JIRA key found in branch "${branch}" (expected ABC-123).`
      );

    const url = `${jiraBaseUrl!.replace(/\/$/, "")}/${key}`;
    await openUrl(url);
    console.log(`Opened ${url}`);
  });

export default openCmd;
