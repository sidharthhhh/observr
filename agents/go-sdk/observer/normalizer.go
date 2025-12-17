package observer

import (
	"regexp"
	"strings"
)

// Normalizer normalizes HTTP routes to prevent high cardinality
type Normalizer struct {
	patterns []*normalizationPattern
}

type normalizationPattern struct {
	regex       *regexp.Regexp
	replacement string
}

// NewNormalizer creates a new route normalizer
func NewNormalizer() *Normalizer {
	return &Normalizer{
		patterns: []*normalizationPattern{
			// UUID patterns: /users/550e8400-e29b-41d4-a716-446655440000 -> /users/:id
			{
				regex:       regexp.MustCompile(`/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`),
				replacement: "/:id",
			},
			// Numeric IDs: /users/12345 -> /users/:id
			{
				regex:       regexp.MustCompile(`/\d+`),
				replacement: "/:id",
			},
			// Hex IDs: /posts/5f8a7b2c3d -> /posts/:id
			{
				regex:       regexp.MustCompile(`/[0-9a-f]{8,}`),
				replacement: "/:id",
			},
			// Email addresses: /users/john@example.com -> /users/:email
			{
				regex:       regexp.MustCompile(`/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`),
				replacement: "/:email",
			},
		},
	}
}

// Normalize normalizes a route path
func (n *Normalizer) Normalize(route string) string {
	// Remove query parameters
	if idx := strings.Index(route, "?"); idx != -1 {
		route = route[:idx]
	}

	// Remove fragments
	if idx := strings.Index(route, "#"); idx != -1 {
		route = route[:idx]
	}

	// Apply normalization patterns
	for _, pattern := range n.patterns {
		route = pattern.regex.ReplaceAllString(route, pattern.replacement)
	}

	// Remove trailing slash (except for root)
	if len(route) > 1 && strings.HasSuffix(route, "/") {
		route = strings.TrimSuffix(route, "/")
	}

	// Ensure route starts with /
	if !strings.HasPrefix(route, "/") {
		route = "/" + route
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
