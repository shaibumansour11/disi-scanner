---
title: Scan a running app
description: Black-box scanning — point DisiScanner at a live URL to find missing headers, exposed files, injectable parameters and weak auth.
---

A **black-box** scan points DisiScanner at a running app by URL. DisiScanner crawls what it
can reach and runs the checks allowed by your [mode and environment](/start/modes/).

## The basic scan

```bash
disiscanner scan --target http://localhost:3000
```

This runs **safe** mode: the crawl plus non-mutating checks (headers, cookie
flags, exposed `.env`/`.git`/backups, CORS, GraphQL introspection, version
disclosure, directory listings, mixed content, and more). You get a graded
report.

## Go deeper on a local app

On localhost you can run the full active suite with no ownership proof:

```bash
disiscanner scan --target http://localhost:3000 --mode active --env dev
```

Active adds the injection and auth probes: SQL injection, OS command injection,
open redirect, reflected XSS, SSRF, path traversal, and (with
[test identities](/usage/idor/)) IDOR.

## Scan a public host

A non-local target in active mode needs [ownership verification](/start/ownership/)
and `--allow-active`:

```bash
# safe is fine with no extra steps
disiscanner scan --target https://staging.example.com --env staging

# active requires the ownership token + opt-in
disiscanner scan --target https://staging.example.com --mode active --env staging --allow-active
```

## Outdated client-side libraries

A black-box scan also flags **known-vulnerable front-end libraries** the page
loads (`app.vulnerable-js-lib`). DisiScanner reads the `<script>` / `<link>` URLs,
extracts each library's name and version — from CDN paths and versioned
filenames like `jquery-1.12.4.min.js`, `cdn.jsdelivr.net/npm/vue@2.6.10`, or
`?ver=3.6.0` — and matches them against OSV, enriched with [KEV + EPSS](/usage/scan-repo/#exploitation-intelligence-kev--epss).

This needs no repository: the version is right there in the asset URL. It covers
the usual suspects (jQuery, jQuery UI, Bootstrap, AngularJS, Vue, React, lodash,
Moment, D3, Handlebars, TinyMCE, CKEditor and more). An exploited library shows
the red **Exploited** marker, exactly like a vulnerable dependency.

## Scan several targets at once

`--target` is repeatable:

```bash
disiscanner scan \
  --target http://localhost:3000 \
  --target http://localhost:3000/admin
```

## Preview without sending anything

```bash
disiscanner scan --target https://example.com --mode active --env prod --dry-run
```

`--dry-run` lists every check that would run and every one it would skip (with
the reason), without making a request.

## Reading the report

Findings are grouped by severity (Critical → Info) and carry a **confidence**
(Confirmed / Likely / Possible), a CWE and OWASP tag, evidence, and a fix. At the
end, DisiScanner prints a **letter grade** for the categories it assessed.

Want the data instead of the report? See [Output: JSON, SARIF, reports](/usage/output/).
