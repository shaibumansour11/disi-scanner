---
title: Installation
description: Install DisiScanner with go install, build it from source, or run it without installing. Requirements and verification.
---

DisiScanner is a single, statically-linked Go binary with no runtime dependencies
(pure-Go SQLite, no CGo). Pick whichever install suits you.

## Install script (recommended)

**macOS / Linux:**

```bash
curl -fsSL https://disiscanner.example.com/install.sh | sh
```

**Windows (PowerShell):**

```powershell
irm https://disiscanner.example.com/install.ps1 | iex
```

These download the latest prebuilt binary for your OS and architecture from
[GitHub releases](https://github.com/shaibumansour11/disi-scanner/releases) and put `disiscanner`
on your `PATH`. Set `DISISCANNER_VERSION` to pin a version, or `DISISCANNER_INSTALL_DIR`
(Unix) to choose where it lands.

## Requirements

- **Go 1.24+** to install from source or with `go install`.
- A terminal. DisiScanner runs on Linux, macOS and Windows.
- For the **reachable-CVE check**, the optional [`govulncheck`](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck)
  binary matching your Go toolchain. DisiScanner skips the check gracefully if it is
  absent.

## go install

```bash
# from a checkout of the repository
go install ./cmd/disiscanner
```

The binary lands in `$(go env GOPATH)/bin`. Make sure that is on your `PATH`.

## From source

```bash
git clone https://github.com/shaibumansour11/disi-scanner
cd disi-scanner
go build -o disiscanner ./cmd/disiscanner
./disiscanner version
```

## Run without installing

```bash
go run ./cmd/disiscanner scan --target http://localhost:3000
```

## Verify

```bash
disiscanner version
```

You should see the version string (for example `disiscanner 0.3.0`).

## Next

Head to the [Quickstart](/start/quickstart/) to run your first scan, or read how
[modes & environments](/start/modes/) keep scans safe.
