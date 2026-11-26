import simpleGit from "simple-git";

const git = simpleGit();

export async function currentBranch() {
  const branchSummary = await git.branch();
  if (!branchSummary.current) {
    throw new Error("Detached HEAD (not on a branch).");
  }
  return branchSummary.current;
}

export async function originUrl() {
  const remotes = await git.getRemotes(true);
  const origin = remotes.find((remote) => remote.name === "origin");
  if (!origin || !origin.refs.fetch) {
    throw new Error("No origin remote found.");
  }
  return origin.refs.fetch;
}

export function jiraKeyFromBranch(branch: string) {
  const m = branch.toUpperCase().match(/([A-Z][A-Z0-9]+-\d+)/);
  return m?.[1] ?? null;
}

export type BitbucketRemote =
  | { kind: "cloud"; host: "bitbucket.org"; workspace: string; repo: string }
  | { kind: "server"; host: string; project: string; repo: string };

export function parseBitbucketRemote(remote: string): BitbucketRemote | null {
  // Support ssh/https forms
  const sshColon = remote.match(/^git@([^:]+):(.+)$/);
  const sshUrl = remote.match(/^ssh:\/\/[^@]+@([^/]+)[:/](.+)$/);
  const https = remote.match(/^https?:\/\/([^/]+)\/(.+)$/);

  let host: string | undefined;
  let path: string | undefined;
  if (sshColon) {
    host = sshColon[1];
    path = sshColon[2];
  } else if (sshUrl) {
    host = sshUrl[1];
    path = sshUrl[2];
  } else if (https) {
    host = https[1];
    path = https[2];
  } else {
    return null;
  }
  if (!host || !path) {
    return null;
  }

  path = path.replace(/\.git$/, "");

  if (host === "bitbucket.org") {
    const [workspace, repo] = path.split("/");
    if (!workspace || !repo) return null;
    return { kind: "cloud", host: "bitbucket.org", workspace, repo };
  }

  path = path.replace(/^scm\//i, "");
  const [project, repo] = path.split("/");
  if (!project || !repo) return null;
  return { kind: "server", host, project, repo };
}

export function buildCreatePrUrl(remote: BitbucketRemote, branch: string) {
  if (remote.kind === "cloud") {
    return `https://bitbucket.org/${remote.workspace}/${
      remote.repo
    }/pull-requests/new?source=${encodeURIComponent(branch)}`;
  }
  return `https://${remote.host}/projects/${remote.project}/repos/${
    remote.repo
  }/pull-requests?create&sourceBranch=${encodeURIComponent(
    `refs/heads/${branch}`
  )}`;
}
