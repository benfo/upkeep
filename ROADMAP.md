# Roadmap

Ideas not built yet, roughly in order of how much they'd help day to day.

- Auto-restart on crash. Opt in per service in `.devx.json`, with a growing delay between attempts so a broken service doesn't loop.
- Explain port clashes. A yellow dot should name the process holding the port (name and pid) and offer to stop it after a confirmation. RS, Gateway and the compose gateway all want :5000, so this comes up often.
- Stop leftover containers. Let `s` stop a compose service left running by an earlier session, which devx currently shows yellow and won't touch.
- Health checks. An optional URL per service, such as `/health`, so ready means the service answers rather than just that its port is open.
- CPU and memory per service in the list, refreshed every few seconds, to spot the one that's spinning.
- Line timestamps. `t` shows when each log line arrived, for services that don't print their own.
- `dotnet watch` per service, toggled on the selected service instead of `--watch` for everything.
- Process id in the log title, to pick the right process when attaching the VS Code debugger.
- Collapsible groups. Space folds a folder group the same way it folds a preset.
- Before-start steps. A one-off command, such as migrations, that runs and must succeed before a service starts. Procfile projects currently chain it with `&&`.
- A log index per service, if log volume ever makes the shared buffer slow. Measured at well under a millisecond per frame with 100,000 lines, so not needed yet.
