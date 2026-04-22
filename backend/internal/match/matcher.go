// Package match performs case-insensitive substring matching of user-defined
// keywords against certificate CN and DNS SAN values.
package match

import "strings"

// Result describes a single keyword hit on a certificate.
type Result struct {
	Domain  string
	Keyword string
}

// Matcher keeps a normalized keyword set ready for fast matching across many
// certificates within a polling cycle.
type Matcher struct {
	keywords []string // original case preserved for reporting
	lower    []string // lower-cased for comparison
}

// New builds a Matcher from the given keywords. Empty strings are discarded.
func New(keywords []string) *Matcher {
	m := &Matcher{
		keywords: make([]string, 0, len(keywords)),
		lower:    make([]string, 0, len(keywords)),
	}
	for _, k := range keywords {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		m.keywords = append(m.keywords, k)
		m.lower = append(m.lower, strings.ToLower(k))
	}
	return m
}

// Empty reports whether the matcher has any configured keywords.
func (m *Matcher) Empty() bool {
	return len(m.lower) == 0
}

// Match returns every (domain, keyword) hit across the common name and DNS
// SANs. A match is emitted at most once per (domain, keyword) pair.
func (m *Matcher) Match(commonName string, dnsNames []string) []Result {
	if m.Empty() {
		return nil
	}

	seen := make(map[[2]string]struct{})
	candidates := make([]string, 0, 1+len(dnsNames))
	if cn := strings.TrimSpace(commonName); cn != "" {
		candidates = append(candidates, cn)
	}
	for _, n := range dnsNames {
		if n = strings.TrimSpace(n); n != "" {
			candidates = append(candidates, n)
		}
	}

	var out []Result
	for _, domain := range candidates {
		lower := strings.ToLower(domain)
		for i, kw := range m.lower {
			if !strings.Contains(lower, kw) {
				continue
			}
			key := [2]string{domain, m.keywords[i]}
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			out = append(out, Result{Domain: domain, Keyword: m.keywords[i]})
		}
	}
	return out
}
