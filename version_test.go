package hermes

import (
	"regexp"
	"testing"
)

// The release workflow only accepts a plain MAJOR.MINOR.PATCH on a line of its
// own. Catch a malformed VERSION here, in a pull request, instead of in a
// release that then publishes nothing.
func TestVersionIsPlainSemver(t *testing.T) {
	if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`).MatchString(Version()) {
		t.Fatalf("VERSION must hold one line like 1.2.3, got %q", Version())
	}
}
