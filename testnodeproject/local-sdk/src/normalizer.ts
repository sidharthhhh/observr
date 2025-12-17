/**
 * Normalizes HTTP routes to prevent high cardinality
 */
export class RouteNormalizer {
    private patterns: Array<{ regex: RegExp; replacement: string }>;

    constructor() {
        this.patterns = [
            // UUID patterns: /users/550e8400-e29b-41d4-a716-446655440000 -> /users/:id
            {
                regex: /\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi,
                replacement: '/:id',
            },
            // Numeric IDs: /users/12345 -> /users/:id
            {
                regex: /\/\d+/g,
                replacement: '/:id',
            },
            // Hex IDs: /posts/5f8a7b2c3d -> /posts/:id
            {
                regex: /\/[0-9a-f]{8,}/gi,
                replacement: '/:id',
            },
            // Email addresses: /users/john@example.com -> /users/:email
            {
                regex: /\/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}/g,
                replacement: '/:email',
            },
        ];
    }

    /**
     * Normalize a route path
     */
    normalize(route: string): string {
        // Remove query parameters
        let normalized = route.split('?')[0];

        // Remove fragments
        normalized = normalized.split('#')[0];

        // Apply normalization patterns
        for (const pattern of this.patterns) {
            normalized = normalized.replace(pattern.regex, pattern.replacement);
        }

        // Remove trailing slash (except for root)
        if (normalized.length > 1 && normalized.endsWith('/')) {
            normalized = normalized.slice(0, -1);
        }

        // Ensure route starts with /
        if (!normalized.startsWith('/')) {
            normalized = '/' + normalized;
        }

        return normalized;
    }

    /**
     * Add a custom normalization pattern
     */
    addPattern(regex: RegExp, replacement: string): void {
        this.patterns.push({ regex, replacement });
    }
}
