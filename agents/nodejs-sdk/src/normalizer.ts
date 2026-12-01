/**
 * Normalizes HTTP routes to prevent high cardinality
 */
export class RouteNormalizer {
    private emailRegex = /^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$/;
    private uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
    private numericRegex = /^\d+$/;
    private hexRegex = /^[0-9a-f]{8,}$/i;
    private patterns: Array<{ regex: RegExp; replacement: string }> = [];

    /**
     * Normalize a route path
     */
    normalize(route: string): string {
        let normalized = route.split('?')[0].split('#')[0];

        if (!normalized.startsWith('/')) {
            normalized = '/' + normalized;
        }
        if (normalized.length > 1 && normalized.endsWith('/')) {
            normalized = normalized.slice(0, -1);
        }

        const segments = normalized.split('/');
        for (let i = 0; i < segments.length; i++) {
            const seg = segments[i];
            if (!seg) continue;
            if (this.emailRegex.test(seg)) {
                segments[i] = ':email';
            } else if (this.uuidRegex.test(seg) || this.numericRegex.test(seg) || this.hexRegex.test(seg)) {
                segments[i] = ':id';
            }
        }
        normalized = segments.join('/');

        for (const pattern of this.patterns) {
            normalized = normalized.replace(pattern.regex, pattern.replacement);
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
