// Package skills bundles exactly the same agent instructions that the CLI publishes.
package skills

import _ "embed"

//go:embed context-web/SKILL.md
var Web []byte

//go:embed context-build/SKILL.md
var Build []byte
