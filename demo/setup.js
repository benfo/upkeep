// Copies the demo project to a folder outside any git repo, because upkeep works on the repo around it
// and would otherwise pick up upkeep's own. Run: node demo/setup.js [folder]
const fs = require("fs");
const os = require("os");
const path = require("path");

const target = path.resolve(process.argv[2] || path.join(os.tmpdir(), "acme-shop"));
fs.rmSync(target, { recursive: true, force: true });
fs.cpSync(path.join(__dirname, "acme-shop"), target, { recursive: true });
console.log(`Demo project is at ${target}\n\n  cd "${target}"\n  up start shop\n`);
