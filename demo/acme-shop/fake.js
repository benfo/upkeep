// A stand-in service for upkeep's demo: it listens on a port and logs like the real thing would.
// Usage: node fake.js <vite|next|api|worker|mail|docs|task> [--port] [port] [label]
const http = require("http");

const [kind = "api", ...rest] = process.argv.slice(2);
const port = Number(rest.find((arg) => /^\d+$/.test(arg))) || 0;
const label = rest.find((arg) => /^[a-z]+$/.test(arg)) || "";
const colour = (code, text) => `\x1b[${code}m${text}\x1b[0m`;
const dim = (t) => colour(2, t), green = (t) => colour(32, t), yellow = (t) => colour(33, t), red = (t) => colour(31, t), cyan = (t) => colour(36, t);
const pick = (list) => list[Math.floor(Math.random() * list.length)];
const between = (low, high) => low + Math.floor(Math.random() * (high - low));
const wait = (ms) => new Promise((done) => setTimeout(done, ms));
const say = (text) => console.log(text);

// every runs the step again and again, a random while apart.
async function every(low, high, step) {
  for (;;) {
    await wait(between(low, high));
    step();
  }
}

function listen() {
  if (port) http.createServer((_, res) => res.end("ok\n")).listen(port);
}

const pages = ["/", "/products", "/products/blue-kettle", "/basket", "/checkout", "/account/orders"];
const routes = ["GET /products", "GET /products/42", "POST /basket/items", "GET /basket", "POST /orders", "GET /orders/1088", "GET /health"];

const kinds = {
  async vite() {
    say(`\n  ${green("VITE v7.1.4")}  ${dim("ready in")} 412 ms\n`);
    await wait(300);
    listen();
    say(`  ${green("➜")}  Local:   ${cyan(`http://localhost:${port}/`)}`);
    say(`  ${green("➜")}  API:     ${dim(process.env.API_URL || "not set")}`);
    every(2500, 7000, () => say(`${dim(new Date().toLocaleTimeString())} ${cyan("[vite]")} ${green("hmr update")} ${dim(pick(["/src/pages/Basket.tsx", "/src/components/ProductCard.tsx", "/src/styles/theme.css"]))}`));
  },
  async next() {
    say(`  ${cyan("▲ Next.js 16.0.2")}`);
    await wait(500);
    listen();
    say(`  - Local:        http://localhost:${port}`);
    say(` ${green("✓")} Ready in 1.3s`);
    every(2000, 6000, () => {
      const page = pick(["/orders", "/orders/1088", "/customers", "/stock", "/login"]);
      say(` ${green("✓")} Compiled ${page} in ${between(40, 400)}ms`);
      say(` GET ${page} ${green("200")} in ${between(20, 300)}ms`);
    });
    every(15000, 30000, () => say(` ${yellow("⚠")} Warning: image at /stock is missing the "sizes" prop`));
  },
  async api() {
    say(`${dim("info")}  connecting to postgres://localhost:5432/shop`);
    await wait(700);
    say(`${dim("info")}  ran 0 migrations, schema is current`);
    listen();
    say(`${dim("info")}  listening on http://localhost:${port}`);
    every(800, 3000, () => say(`${dim("info")}  ${pick(routes)} ${green("200")} ${between(2, 90)}ms`));
    every(12000, 25000, () => say(`${yellow("warn")}  slow query (${between(600, 1900)}ms): select * from orders where customer_id = $1`));
    every(40000, 70000, () => say(`${red("error")} POST /orders 500 payment provider timed out after 5000ms`));
  },
  async worker() {
    say("worker started, polling queue 'orders' every 2s");
    let job = 5100;
    every(2500, 6000, () => {
      job++;
      say(`job ${job} ${pick(["send-receipt", "reserve-stock", "sync-invoice", "resize-image"])} done in ${between(30, 900)}ms`);
    });
    every(30000, 50000, () => say(`${yellow("warn")} job ${job} sync-invoice retried (attempt 2 of 5)`));
  },
  async mail() {
    listen();
    say(`SMTP server listening on localhost:${port}`);
    every(6000, 15000, () => say(`received "${pick(["Your order is on its way", "Reset your password", "Receipt for order 1088"])}" for ${pick(["sam", "alex", "robin"])}@example.com`));
  },
  async docs() {
    say("Building documentation...");
    await wait(900);
    listen();
    say(`Documentation built in 0.84 seconds`);
    say(`Serving on http://localhost:${port}/`);
    every(8000, 20000, () => say(`Detected file changes, rebuilt in 0.${between(10, 90)} seconds`));
  },
  // task is a one-off script such as lint or test: it prints a few lines and ends.
  async task() {
    say(`> ${label}`);
    for (const page of pages.slice(0, 4)) {
      await wait(between(300, 700));
      say(`${green("✓")} ${label} ${dim("src/pages" + (page === "/" ? "/Home" : page) + ".tsx")}`);
    }
    say(`\n${green("Done")} in ${between(2, 5)}.${between(1, 9)}s`);
    process.exit(0);
  },
};

(kinds[kind] || kinds.api)();
