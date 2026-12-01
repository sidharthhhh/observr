package observer

import (
	"regexp"
	"strings"
)

// Normalizer normalizes HTTP routes to prevent high cardinality
type Normalizer struct {
	emailRegex   *regexp.Regexp
	uuidRegex    *regexp.Regexp
	numericRegex *regexp.Regexp
	hexRegex     *regexp.Regexp
	patterns     []*normalizationPattern
}

type normalizationPattern struct {
	regex       *regexp.Regexp
	replacement string
}

// NewNormalizer creates a new route normalizer
func NewNormalizer() *Normalizer {
	return &Normalizer{
		emailRegex:   regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
		uuidRegex:    regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`),
		numericRegex: regexp.MustCompile(`^\d+$`),
		hexRegex:     regexp.MustCompile(`^[0-9a-fA-F]{8,}$`),
	}
}

// Normalize normalizes a route path
func (n *Normalizer) Normalize(route string) string {
	// Remove query parameters and fragments
	if idx := strings.Index(route, "?"); idx != -1 {
		route = route[:idx]
	}
	if idx := strings.Index(route, "#"); idx != -1 {
		route = route[:idx]
	}

	// Ensure route starts with /
	if !strings.HasPrefix(route, "/") {
		route = "/" + route
	}

	// Remove trailing slash (except for root)
	if len(route) > 1 && strings.HasSuffix(route, "/") {
		route = strings.TrimSuffix(route, "/")
	}

	// Normalize segment-by-segment to avoid partial matches (e.g., hex starting with digits)
	segments := strings.Split(route, "/")
	for i, seg := range segments {
		if seg == "" {
			continue
		}
		switch {
		case n.emailRegex.MatchString(seg):
			segments[i] = ":email"
		case n.uuidRegex.MatchString(seg), n.numericRegex.MatchString(seg), n.hexRegex.MatchString(seg):
			segments[i] = ":id"
		}
	}
	route = strings.Join(segments, "/")

	// Apply any custom normalization patterns
	for _, pattern := range n.patterns {
		route = pattern.regex.ReplaceAllString(route, pattern.replacement)
	}

	return route
}

// AddPattern adds a custom normalization pattern
func (n *Normalizer) AddPattern(regex *regexp.Regexp, replacement string) {
	n.patterns = append(n.patterns, &normalizationPattern{
		regex:       regex,
		replacement: replacement,
	})
}
