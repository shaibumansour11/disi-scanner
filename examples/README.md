# Examples

- **[gin-mount/](gin-mount/)** — a minimal Gin app that mounts DisiScanner with one
  line (`disiscanner.Mount`). Run it and open the embedded dashboard. Builds as part
  of the module, so it always compiles against the current API.
- **[website-scan/](website-scan/)** — scanning an arbitrary website from the
  CLI, including dry-run, ownership verification and SARIF output.
- **[ci/disiscanner-ci.yml](ci/disiscanner-ci.yml)** — a GitHub Actions workflow that runs
  `disiscanner ci` and uploads SARIF to the Security tab.
