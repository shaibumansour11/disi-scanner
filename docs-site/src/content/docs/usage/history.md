---
title: Scan history & diff
description: DisiScanner saves scans to local SQLite. Compare two scans to see what changed, re-print old reports, and prune old history.
---

DisiScanner saves every scan to a local SQLite file (default `disiscanner.db`). That history
powers the dashboard charts, the `--new-only` CI gate, and the diff command.

## Where history lives

```bash
disiscanner scan --repo . --db disiscanner.db     # default
disiscanner scan --repo . --db ""           # keep nothing
```

The file is pure-Go SQLite — no external database, nothing leaves your machine.

## Diff two scans

```bash
disiscanner diff <scan-a> <scan-b>
```

Shows what changed between two runs: findings that appeared (regressions), ones
that were fixed, and ones that persist. This is the same comparison `disiscanner ci
--new-only` uses to fail only on new or regressed findings.

## List and re-print

```bash
disiscanner report              # list recent scans with their ids
disiscanner report <scan-id>    # re-print a saved scan's report
```

## Prune old scans

```bash
disiscanner prune
```

Deletes scans older than the retention period (default 90 days; configurable via
`retention` in the [config](/reference/configuration/)).

## Typical loop

```bash
# establish a baseline
disiscanner scan --repo . --db disiscanner.db

# later, after changes — fail only on new findings
disiscanner ci --repo . --db disiscanner.db --fail-on high --new-only

# see exactly what changed between the last two
disiscanner diff <previous-id> <latest-id>
```
