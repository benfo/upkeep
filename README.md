# upkeep

Start a project's services from one place and keep an eye on them.

Run `up` in a repo and upkeep finds what can run there, starts what you pick, and shows every service's status and logs in one terminal screen.

![The service list with a preset running and its combined logs](docs/screenshots/list.png)

## Why

Working on one feature often means running several things at once: a frontend, an API, a worker, a database. That usually takes a terminal tab for each, remembering each one's command and the order they start in, and hunting through the tabs when something breaks.

upkeep does that part for you:

- **Nothing to set up.** It reads the project files you already have, so there's no list of services to write or keep up to date.
- **One command instead of many.** Start a named group of services, in the right order, each waiting for the ones it depends on.
- **One place to look.** Every service's status and logs are on one screen, so a crash or an error doesn't go unseen in a tab you weren't watching.
- **No tab to keep open.** Close the list and the services keep running; open it again from any terminal to pick up where you left off.

## What it finds

- .NET web projects (`.csproj`)
- `package.json` packages with a `dev`, `start`, `serve` or `develop` script, run with the package manager named by `packageManager` or the lockfile
- Docker Compose services, with the `docker-compose.override.yml` beside the file applied. When another compose file in the folder has the same service, such as `compose.dev.yml`, that one is listed with its file name, as `compose:compose.dev.yml:db`
- Dockerfiles, built from their own folder and run with the ports they expose. One that a compose service builds, or that sits beside a .NET or Node service, is left out. If a Dockerfile exposes no port, set `port` for it under `overrides`
- Procfile entries
- Anything else you add under `custom` in `.upkeep.json`

## Install

**Windows** (PowerShell)

```powershell
irm https://raw.githubusercontent.com/benfo/upkeep/main/install.ps1 | iex
```

Installs to `%LOCALAPPDATA%\Programs\upkeep` and adds that to your PATH; open a new terminal afterwards.

**macOS and Linux**

```sh
curl -fsSL https://raw.githubusercontent.com/benfo/upkeep/main/install.sh | sh
```

Installs to `/usr/local/bin`, or to `~/.local/bin` when that needs `sudo`.

Both pick the build for your machine and check it against the release's checksums before installing. To install somewhere else or a specific release, set `UPKEEP_INSTALL_DIR` or `UPKEEP_VERSION` (such as `v0.5.0`) first.

To update, run `up update`, or run the install line again. `up update --check` only says whether a newer release exists.

To install by hand, download the archive for your system from the [releases page](https://github.com/benfo/upkeep/releases/latest), check it against `checksums.txt`, and put `up` somewhere on your PATH.

Or build it yourself with Go:

```sh
git clone https://github.com/benfo/upkeep
cd upkeep
go install ./cmd/up
```

## Use

```sh
up ls                  # list the services and presets upkeep found, marking those that run
up                     # open the service list
up --last              # open it and start what was running last time
up --watch             # run .NET services under dotnet watch
up start web api       # open it and start these services or presets
up start compose.yml   # start everything `docker compose up` would
up start --mode local  # use a named mode for this run
up stop                # stop everything left running in the background
up stop web api        # stop these services or presets
up init                # make a folder that isn't a git repo a project
up update              # replace upkeep with the latest release
```

`up` alone takes the same flags as `up start` but no names: services and presets are started by name with `up start`, so a preset can be called anything without clashing with a command.

upkeep runs in a project: a git repo, or a folder with an `.upkeep.json`. Anywhere else it stops without looking through the folder, so starting it by mistake in a folder full of projects doesn't list every service in all of them.

In the list, `m` opens the menu for the selected service, `,` opens settings and `:` finds any service or action by name.

### Leaving services running

`q` stops everything and quits. `d` closes the list and leaves the services running, so they don't need a terminal tab of their own. Run `up` again, in any terminal, to get the list back with every service's logs, including what was printed while it was closed. `up ls` marks what runs, and `up stop` stops it without opening the list.

The services belong to a background process that upkeep starts for each project, not to the list. So closing the terminal window leaves them running too, and opening a second list in the same project shows the same services rather than starting more. If that background process is ever killed, the next `up` names the services it left behind and offers to stop them.

![The menu for a service](docs/screenshots/menu.png)

![Finding an action by name](docs/screenshots/palette.png)

Without a terminal to draw in, such as in a script, `up start <targets>` prints every service's output as one stream. Ctrl+C stops them, and so does `up stop` from another terminal.

## What it does

- **Presets**: named groups of services you start together.
- **Compose files**: a compose file with several services has a row of its own, which starts and stops what `docker compose up` would. Services behind a profile are marked optional and left out of it. `up start compose.yml` does the same.
- **Dependencies**: a service can wait for others to be ready first.
- **Background**: services keep running after the list is closed with `d`, or its terminal is closed, until `q` or `up stop`.
- **Modes**: named sets of environment variables and dependencies per service, such as running against a local or a hosted API.
- **Logs**: per service or combined, with level filter, wrapping and timestamps. Copy lines, or drag along a line to copy part of it. Clear them, or everything up to a selected line, with `ctrl+l`.
- **Scripts**: run a service's other `package.json` scripts into its log.
- **Ports**: shows when a port is already taken, and by what, and offers to free it.
- **Leftover containers**: a compose service already running in a container upkeep didn't start shows a yellow dot, and `s` stops it after asking, whether or not it publishes a port.
- **Notifications**: tells the desktop when something needs you while you're looking elsewhere.
- **No surprise tabs**: dev servers are told not to open the site when they start; `o` opens it when you want it.

## Configure

Settings live in `.upkeep.json` at the repo root. upkeep writes most of it for you, and reloads it when you save. Open it from settings (`,` then `f`) to get completion and checking from a schema.

```json
{
  "presets": {
    "backend": ["dotnet:Acme.Api", "compose:pg"]
  },
  "custom": [
    { "id": "docs", "command": "mkdocs serve -a localhost:$PORT", "port": 8000 }
  ],
  "overrides": {
    "node:web": {
      "dependsOn": ["dotnet:Acme.Api"],
      "modes": [
        { "name": "local", "env": { "API_URL": "http://localhost:5000" } },
        { "name": "hosted", "env": { "API_URL": "https://api.example.com" } }
      ]
    }
  }
}
```

## Releasing

Push a tag and GitHub Actions does the rest: it runs the tests, and if they pass GoReleaser builds every platform and publishes the release.

```sh
git tag v0.6.0
git push origin v0.6.0
```

To try the build without publishing, run `goreleaser release --snapshot --clean`; the archives land in `dist`.
