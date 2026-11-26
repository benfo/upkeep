import Conf from "conf";

export type DevxConfig = {
  jiraBaseUrl: string | undefined;
  bitbucketHost: string | undefined;
};

export const config = new Conf<DevxConfig>({
  projectName: "devx",
  schema: {
    jiraBaseUrl: { type: "string", default: "" },
    bitbucketHost: { type: "string", default: "" },
  },
});

export function getConfig(): DevxConfig {
  return {
    jiraBaseUrl: config.get("jiraBaseUrl"),
    bitbucketHost: config.get("bitbucketHost"),
  };
}
