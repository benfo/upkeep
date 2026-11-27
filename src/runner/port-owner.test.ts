import assert from "node:assert/strict";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { createServer } from "node:net";
import { describe, it } from "node:test";
import { containersFromDockerPs, findPortOwners, nameFromTasklist, ownerFromLsof, pidsFromNetstat, portOwner, stopProcess } from "./port-owner.js";
import { isPortOpen } from "./ports.js";

const NETSTAT = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       2196
  TCP    127.0.0.1:5000         127.0.0.1:61234        ESTABLISHED     9999
  TCP    0.0.0.0:5000           0.0.0.0:0              LISTENING       4321
  TCP    [::]:5000              [::]:0                 LISTENING       4321
  TCP    [::1]:7071             [::]:0                 LISTENING       812
`;

describe("port owners", () => {
  it("reads the listening pid for each port from netstat, ignoring other states", () => {
    assert.deepEqual(pidsFromNetstat(NETSTAT, [5000, 7071, 8080]), new Map([[5000, 4321], [7071, 812]]));
  });

  it("reads the image name from tasklist, and nothing when no process matches", () => {
    assert.equal(nameFromTasklist(`"dotnet.exe","4321","Console","1","120,000 K"\r\n`), "dotnet.exe");
    assert.equal(nameFromTasklist("INFO: No tasks are running which match the specified criteria."), null);
  });

  it("reads the pid and command from lsof", () => {
    assert.deepEqual(ownerFromLsof("p4321\ncnode\n"), { pid: 4321, name: "node" });
    assert.equal(ownerFromLsof(""), null);
  });

  it("maps each published host port to its container, skipping unpublished ones", () => {
    const ps = [
      "aaaa11112222\tweb-gateway-1\t127.0.0.1:15000->15000/tcp, 0.0.0.0:3000->3000/tcp, [::]:3000->3000/tcp",
      "bbbb33334444\tweb-worker-1\t80/tcp",
      "cccc55556666\tweb-db-1\t0.0.0.0:5433->5432/tcp, [::]:5433->5432/tcp",
      "",
    ].join("\n");
    const containers = containersFromDockerPs(ps);
    assert.deepEqual(containers.get(5433), { id: "cccc55556666", name: "web-db-1" });
    assert.deepEqual(containers.get(3000), { id: "aaaa11112222", name: "web-gateway-1" });
    assert.equal(containers.has(5432), false);
    assert.equal(containers.has(80), false);
  });

  it("marks Docker's port forwarders so they aren't offered for stopping", () => {
    assert.equal(portOwner(1, "com.docker.backend.exe").docker, true);
    assert.equal(portOwner(1, "wslrelay.exe").docker, true);
    assert.equal(portOwner(1, "docker-proxy").docker, true);
    assert.equal(portOwner(1, "dotnet.exe").docker, false);
  });

  it("finds a real listener and stops it", async () => {
    const probe = createServer().listen(0, "127.0.0.1");
    await once(probe, "listening");
    const { port } = probe.address() as { port: number };
    probe.close();
    await once(probe, "close");

    const child = spawn(process.execPath, ["-e", `require('net').createServer().listen(${port}, '127.0.0.1', () => console.log('up'))`]);
    await once(child.stdout, "data");

    try {
      const owner = (await findPortOwners([port])).get(port);
      assert.ok(owner);
      assert.equal(owner.pid, child.pid);
      assert.match(owner.name, /^node/i);

      assert.equal(await stopProcess(owner.pid), null);
      await once(child, "exit");
      assert.equal(await isPortOpen(port), false);
    } finally {
      child.kill();
    }
  });
});
