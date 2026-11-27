# Roadmap

Ideas not built yet, roughly in order of how much they'd help day to day.

- Auto-restart on crash. Opt in per service in `.devx.json`, with a growing delay between attempts so a broken service doesn't loop.
- Leftover containers without a published port. `s` stops a container holding a service's port, but a compose service that publishes no port, such as a worker, is invisible to devx when something else started it. Checking `docker compose ps` would show it and let `s` stop it.
- Health checks. An optional URL per service, such as `/health`, so ready means the service answers rather than just that its port is open.
- CPU and memory per service in the list, refreshed every few seconds, to spot the one that's spinning.
- Line timestamps. `t` shows when each log line arrived, for services that don't print their own.
- `dotnet watch` per service, toggled on the selected service instead of `--watch` for everything.
- Collapsible groups. Space folds a folder group the same way it folds a preset.
- Before-start steps. A one-off command, such as migrations, that runs and must succeed before a service starts. Procfile projects currently chain it with `&&`.
- A log index per service, if log volume ever makes the shared buffer slow. Measured at well under a millisecond per frame with 100,000 lines, so not needed yet.
