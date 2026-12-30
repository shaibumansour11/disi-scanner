# Configuration

DisiScanner layers configuration in this order, each overriding the one before:

1. built-in defaults,
2. `disiscanner.yaml` (in the working directory, or `--config <path>`),
3. `DISISCANNER_*` environment variables,
4. command-line flags (only when actually passed).

Unknown keys in `disiscanner.yaml` are rejected, so a typo can't silently disable a
setting. Every option is documented with examples in
[`disiscanner.example.yaml`](../disiscanner.example.yaml).

## Sections

- **targets** — what to scan: name, URL and/or repo, environment, per-target
  active opt-in and criticality.
- **scope** — host and path allowlist.
- **criticality** — weight findings by asset (payments API `1.5`, marketing
  site `0.7`); first matching rule wins.
- **rate_limit / concurrency / check_timeout** — scan pacing.
- **db / retention** — SQLite history file and how long scans are kept.
- **window** — a daily scan window (`start`, `end`, `days`, `timezone`).
- **schedules** — cron scans with per-schedule mode caps.
- **alerts** — Slack, Discord, email and HMAC-signed webhooks for new or
  regressed findings.
- **integrations** — optional Pulse and Sentinel URLs.
- **ai** — optional, redacted AI explanations via the Vercel AI Gateway.

## Secrets come from the environment

These are never read from `disiscanner.yaml`:

| Variable | Purpose |
|----------|---------|
| `DISISCANNER_SIGNING_KEY` | Signs the `X-DisiScanner-Scan` header (share with Sentinel). |
| `DISISCANNER_JWT_SECRET` | Dashboard session signing key. |
| `DISISCANNER_USERNAME` / `DISISCANNER_PASSWORD` | Dashboard login. |
| `DISISCANNER_SLACK_WEBHOOK` / `DISISCANNER_DISCORD_WEBHOOK` | Alert webhooks. |
| `DISISCANNER_SMTP_PASSWORD` | Email alert SMTP password. |
| `DISISCANNER_PULSE_TOKEN` / `DISISCANNER_SENTINEL_TOKEN` | Integration auth. |
| `AI_GATEWAY_API_KEY` | Vercel AI Gateway key (required for AI features). |

Other `DISISCANNER_*` overrides: `DISISCANNER_ENV`, `DISISCANNER_MODE`, `DISISCANNER_TARGETS`,
`DISISCANNER_DB`, `DISISCANNER_RATE_LIMIT`, `DISISCANNER_CONCURRENCY`, `DISISCANNER_CHECK_TIMEOUT`,
`DISISCANNER_RETENTION`, `DISISCANNER_APP_NAME`.

## Dashboard credentials

The defaults (`admin` / `disiscanner`) are refused outside `dev`. Set
`DISISCANNER_USERNAME` and `DISISCANNER_PASSWORD` (and a `DISISCANNER_JWT_SECRET`, or sessions
end on restart) before serving the dashboard in staging or production.
