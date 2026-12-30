---
title: Updating DisiScanner
description: DisiScanner keeps itself current — it checks for a new release and self-updates on your next run — or update on demand with disiscanner update.
---

:::note
Updates are off until a release repository is set: put your `owner/name` in `Repo`
in `selfupdate/selfupdate.go` and rebuild. Until then the automatic check is
skipped and `disiscanner update` reports that no repository is configured.
:::

Once that is set, DisiScanner keeps itself up to date.

## Automatic

On a normal command, DisiScanner checks GitHub for a newer release **at most once a
day**. When one is out, it downloads it, replaces its own binary, and relaunches
your command on the new version — so the next time you run DisiScanner after a release,
you are already on it. You will see:

```
DisiScanner v0.5.0 is available (you have v0.4.16). Updating…
Updated to v0.5.0. Relaunching…
```

The check is quiet and safe: if GitHub is unreachable it is skipped, and it never
blocks or fails your command.

### When it does *not* auto-update

- In **CI** (the `CI` environment variable is set) — builds stay reproducible.
- For `disiscanner serve` (long-running) and `disiscanner ci`.
- For a local/dev build (no released version to compare).
- When you turn it off:

```bash
export DISISCANNER_NO_UPDATE=1
```

## On demand

```bash
disiscanner update          # check and install the latest release
disiscanner update --check  # only tell me if one is available
```

`disiscanner update` works regardless of the auto-update setting, and replaces the
running binary in place (on Windows the old one is moved aside automatically).

## How it works

DisiScanner downloads the release asset for your OS/architecture from
[GitHub Releases](https://github.com/shaibumansour11/disi-scanner/releases), verifies it is the
right artifact, and swaps it into place atomically. If anything goes wrong the
current binary is left untouched.
