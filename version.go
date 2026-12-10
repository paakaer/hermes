// Package hermes holds what is shared by the whole program and has no better
// home: the version number.
package hermes

import (
	_ "embed"
	"strings"
)

// The one place the version is written. `.github/workflows/release.yml` reads
// the same file, so the release is named after exactly what the program
// reports. It is part of the program (embedded), so it is right for `go
// install`, `go run` and the downloadable builds alike.
//
//go:embed VERSION
var version string

// Version returns the version, such as "0.1.0", without a leading "v".
func Version() string {
	return strings.TrimSpace(version)
}
