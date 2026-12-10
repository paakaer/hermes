// Package auth handles family sign-in: the email allowlist, session cookies
// and Google OAuth.
package auth

import "strings"

// Allowlist is the set of family emails allowed to sign in.
// An empty allowlist lets nobody in.
type Allowlist map[string]struct{}

// ParseAllowlist reads a comma, semicolon or space separated list of emails.
func ParseAllowlist(raw string) Allowlist {
	a := Allowlist{}
	for _, e := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t' }) {
		if e = normalize(e); e != "" {
			a[e] = struct{}{}
		}
	}
	return a
}

// Allows reports whether email is on the list, ignoring case.
func (a Allowlist) Allows(email string) bool {
	if email = normalize(email); email == "" {
		return false
	}
	_, ok := a[email]
	return ok
}

func normalize(email string) string { return strings.ToLower(strings.TrimSpace(email)) }
