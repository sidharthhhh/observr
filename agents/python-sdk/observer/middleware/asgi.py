"""ASGI middleware for Observer"""

import time
from typing import Callable, Awaitable
from observer.client import ObserverClient


class ObserverASGIMiddleware:
    """ASGI middleware for Observer (works with FastAPI, Starlette, etc.)"""
    
    def __init__(self, app: Callable, client: ObserverClient):
        self.app = app
        self.client = client
    
    async def __call__(self, scope, receive, send):
        if scope["type"] != "http":
            await self.app(scope, receive, send)
            return
        
        start_time = time.time()
        status_code = 200
        
        async def send_wrapper(message):
            nonlocal status_code
            if message["type"] == "http.response.start":
                status_code = message["status"]
            await send(message)
        
        try:
            await self.app(scope, receive, send_wrapper)
        finally:
            # Calculate latency
            latency = (time.time() - start_time) * 1000  # Convert to ms
            
            # Get route
            route = scope.get("path", "/")
            
            # Track metrics
            self.client.track(
                method=scope.get("method", "GET"),
                route=route,
                status_code=status_code,
                latency_ms=latency,
            )
