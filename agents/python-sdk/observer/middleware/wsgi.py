"""WSGI middleware for Observer (Flask, Django)"""

import time
from typing import Callable, List, Tuple, Any
from observer.client import ObserverClient


class ObserverWSGIMiddleware:
    """WSGI middleware for Observer (works with Flask, Django, etc.)"""
    
    def __init__(self, app: Callable, client: ObserverClient):
        self.app = app
        self.client = client
    
    def __call__(self, environ: dict, start_response: Callable) -> List[bytes]:
        start_time = time.time()
        status_code = 200
        
        def start_response_wrapper(status: str, headers: List[Tuple[str, str]], exc_info: Any = None):
            nonlocal status_code
            # Extract status code from status string (e.g., "200 OK")
            status_code = int(status.split()[0])
            return start_response(status, headers, exc_info)
        
        try:
            response = self.app(environ, start_response_wrapper)
            return response
        finally:
            # Calculate latency
            latency = (time.time() - start_time) * 1000
            
            # Get route
            route = environ.get("PATH_INFO", "/")
            
            # Track metrics
            self.client.track(
                method=environ.get("REQUEST_METHOD", "GET"),
                route=route,
                status_code=status_code,
                latency_ms=latency,
            )
