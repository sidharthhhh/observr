"""Route normalization to prevent high cardinality"""

import re
from typing import List, Tuple


class RouteNormalizer:
    """Normalizes HTTP routes to prevent high cardinality"""
    
    def __init__(self):
        self.patterns: List[Tuple[re.Pattern, str]] = [
            # UUID patterns: /users/550e8400-... -> /users/:id
            (re.compile(r'/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}', re.IGNORECASE), '/:id'),
            # Numeric IDs: /users/12345 -> /users/:id
            (re.compile(r'/\d+'), '/:id'),
            # Hex IDs: /posts/5f8a7b2c3d -> /posts/:id
            (re.compile(r'/[0-9a-f]{8,}', re.IGNORECASE), '/:id'),
            # Email addresses: /users/john@example.com -> /users/:email
            (re.compile(r'/[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}'), '/:email'),
        ]
    
    def normalize(self, route: str) -> str:
        """Normalize a route path"""
        # Remove query parameters
        normalized = route.split('?')[0]
        
        # Remove fragments
        normalized = normalized.split('#')[0]
        
        # Apply normalization patterns
        for pattern, replacement in self.patterns:
            normalized = pattern.sub(replacement, normalized)
        
        # Remove trailing slash (except for root)
        if len(normalized) > 1 and normalized.endswith('/'):
            normalized = normalized[:-1]
        
        # Ensure route starts with /
        if not normalized.startswith('/'):
            normalized = '/' + normalized
        
        return normalized
    
    def add_pattern(self, pattern: re.Pattern, replacement: str) -> None:
        """Add a custom normalization pattern"""
        self.patterns.append((pattern, replacement))
