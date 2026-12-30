// Package all blank-imports every built-in collector so their init()
// functions register their checks into core.DefaultRegistry. Import this
// package (for side effects) anywhere the full check set should be active:
//
//	import _ "disiscanner/collectors/all"
//
// The disiscanner CLI already imports it, so `disiscanner scan`, `disiscanner ci` and
// `disiscanner serve` get every collector. Library users who call disiscanner.Mount and
// want checks should add the same blank import to their program.
//
// To add a collector: create its package under collectors/, then add one
// blank-import line below. Nothing else needs to change — scoring, the
// dashboard, SARIF and the compliance view pick it up automatically.
package all

// Collectors register here as they are implemented. Keep the list sorted.
//
// Note on authz: only its implemented checks (auth.jwt, auth.missing,
// auth.cors) register; auth.idor and auth.mass-assignment stay dormant until
// DisiScanner has a test-identity config surface (see collectors/authz).
import (
	_ "disiscanner/collectors/authz"
	_ "disiscanner/collectors/clientlib"
	_ "disiscanner/collectors/clientside"
	_ "disiscanner/collectors/codeaudit"
	_ "disiscanner/collectors/config"
	_ "disiscanner/collectors/crawl"
	_ "disiscanner/collectors/dast"
	_ "disiscanner/collectors/dns"
	_ "disiscanner/collectors/dockerfile"
	_ "disiscanner/collectors/exposure"
	_ "disiscanner/collectors/fingerprint"
	_ "disiscanner/collectors/framework"
	_ "disiscanner/collectors/headers"
	_ "disiscanner/collectors/infodisc"
	_ "disiscanner/collectors/netsweep"
	_ "disiscanner/collectors/phpruntime"
	_ "disiscanner/collectors/ports"
	_ "disiscanner/collectors/sca"
	_ "disiscanner/collectors/secrets"
	_ "disiscanner/collectors/templates"
	_ "disiscanner/collectors/tls"
	_ "disiscanner/collectors/vulncheck"
)
