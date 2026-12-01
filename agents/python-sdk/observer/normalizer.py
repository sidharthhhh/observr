"""Route normalization to prevent high cardinality"""

import re
from typing import List, Tuple


class RouteNormalizer:
    """Normalizes HTTP routes to prevent high cardinality"""

    def __init__(self):
        self.email_regex = re.compile(r'^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$')
        self.uuid_regex = re.compile(
            r'^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$',
            re.IGNORECASE,
        )
        self.numeric_regex = re.compile(r'^\d+$')
        self.hex_regex = re.compile(r'^[0-9a-f]{8,}$', re.IGNORECASE)
        self.patterns: List[Tuple[re.Pattern, str]] = []

    def normalize(self, route: str) -> str:
        """Normalize a route path"""
        normalized = route.split('?')[0].split('#')[0]

        if not normalized.startswith('/'):
            normalized = '/' + normalized
        if len(normalized) > 1 and normalized.endswith('/'):
            normalized = normalized[:-1]

        segments = normalized.split('/')
        for i, seg in enumerate(segments):
            if not seg:
                continue
            if self.email_regex.match(seg):
                segments[i] = ':email'
            elif (
                self.uuid_regex.match(seg)
                or self.numeric_regex.match(seg)
                or self.hex_regex.match(seg)
            ):
                segments[i] = ':id'
        normalized = '/'.join(segments)

        for pattern, replacement in self.patterns:
            normalized = pattern.sub(replacement, normalized)

        return normalized

    def add_pattern(self, pattern: re.Pattern, replacement: str) -> None:
        """Add a custom normalization pattern"""
        self.patterns.append((pattern, replacement))
