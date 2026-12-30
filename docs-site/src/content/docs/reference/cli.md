---
title: CLI reference
description: Every DisiScanner command and flag — scan, ci, serve, diff, report, ownership, prune, version.
---

DisiScanner's root command is `disiscanner`. Run `disiscanner <command> --help` for the authoritative
flag list on your installed version.

```
disiscanner — Point it at your app. See every way in.
```

## Global

| Flag | Meaning |
|---|---|
| `--config <path>` | Path to a config file (otherwise DisiScanner searches for one) |
| `-h, --help` | Help for any command |

## `disiscanner init`

Write a `disiscanner.yaml` in the current directory with every common setting at its
default (and the dashboard login), so settings are easy to change.

```bash
disiscanner init          # writes disiscanner.yaml
disiscanner init --force  # overwrite an existing one
```

## `disiscanner lab`

Clone DisiScanner's deliberately-vulnerable lab app and run a source scan on it — the
fastest way to see DisiScanner find real issues. Prints the steps to also scan it live.

```bash
disiscanner lab                  # clones into ./disiscanner-lab and scans lab/ source
disiscanner lab --dir ./demo     # clone somewhere else
disiscanner lab --mode safe      # scan mode for the source scan
```

## `disiscanner sbom`

Generate a CycloneDX 1.6 SBOM of a repo's dependencies, with each component's
known vulnerabilities (CISA KEV + FIRST EPSS) embedded. See
[Generate an SBOM](/usage/sbom/).

```bash
disiscanner sbom --repo .                 # print to stdout
disiscanner sbom --repo . -o sbom.cdx.json
disiscanner sbom --repo . --no-vulns      # components only (no network)
```

## `disiscanner update`

Update DisiScanner to the latest [release](https://github.com/shaibumansour11/disi-scanner/releases).
DisiScanner also self-updates automatically (once a day, on your next run); see
[Updating DisiScanner](/start/updating/).

```bash
disiscanner update          # check and install the latest
disiscanner update --check  # only report whether one is available
```

## `disiscanner scan`

Run a scan and print the report.

| Flag | Default | Meaning |
|---|---|---|
| `-t, --target <url>` | — | Target URL (repeatable) |
| `--repo <path>` | — | Local repo path for code & supply-chain checks |
| `-m, --mode <mode>` | `safe` | `passive` \| `safe` \| `active` \| `intrusive` |
| `-e, --env <env>` | `dev` | `dev` \| `staging` \| `prod` (caps the mode) |
| `--db <file>` | `disiscanner.db` | SQLite history file (`""` keeps nothing) |
| `--allow-active` | `false` | Per-target opt-in: active in prod, intrusive in staging |
| `--dry-run` | `false` | Print what would run, run nothing |
| `--json` | `false` | Print JSON instead of the report |
| `--sarif <file>` | — | Also write SARIF 2.1.0 to this file |
| `--export <formats>` | — | Also write `disiscanner-report.<ext>` here: any of `md,html,txt,json` |
| `--check-timeout <dur>` | `60s` | Max time per check (e.g. `120s`); raise it for slow targets |
| `--network <cidr>` | — | Sweep a CIDR range for exposed services (repeatable); see [Scan a network](/usage/network/). Authorized networks only |
| `--templates <dir>` | — | Directory of extra YAML [detection templates](/usage/templates/) (also `DISISCANNER_TEMPLATES`) |
| `--sbom <file>` | — | Also write a CycloneDX SBOM (with KEV/EPSS) of `--repo` to this file |
| `--serve` | `false` | After the scan, open the dashboard (runs until Ctrl+C) |
| `--serve-addr <addr>` | `:9090` | Address for the `--serve` dashboard |

```bash
disiscanner scan --target http://localhost:3000 --mode active --env dev
disiscanner scan --repo . --sarif disiscanner.sarif
```

## `disiscanner ci`

Scan and exit non-zero on findings — for pull-request gating. Takes all `scan`
flags, plus:

| Flag | Default | Meaning |
|---|---|---|
| `--fail-on <severity>` | `high` | Fail when a finding is at or above this severity |
| `--new-only` | `false` | Only count findings new or regressed since the last scan |

```bash
disiscanner ci --repo . --fail-on high --new-only
```

## `disiscanner serve`

Run the dashboard and any scheduled scans.

```bash
disiscanner serve
```

Dashboard credentials come from the [config](/reference/configuration/); defaults
are refused outside `dev`.

## `disiscanner diff`

Compare two saved scans.

```bash
disiscanner diff <scan-a> <scan-b>
```

## `disiscanner report`

List recent scans, or re-print one.

```bash
disiscanner report              # list
disiscanner report <scan-id>    # re-print
```

## `disiscanner ownership`

Print the token that proves you own a target (required for active scans of a
non-local host).

| Flag | Meaning |
|---|---|
| `-t, --target <url>` | Target URL (required) |

```bash
disiscanner ownership --target https://example.com
```

## `disiscanner prune`

Delete scans older than the retention period.

```bash
disiscanner prune
```

## `disiscanner version`

```bash
disiscanner version
```
