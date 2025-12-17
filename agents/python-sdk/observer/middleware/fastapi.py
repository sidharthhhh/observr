"""FastAPI-specific middleware"""

import time
from fastapi import Request
from starlette.middleware.base import BaseHTTPMiddleware, RequestResponseEndpoint
from starlette.responses import Response
from observer.client import ObserverClient


class ObserverFastAPIMiddleware(BaseHTTPMiddleware):
    """FastAPI middleware for Observer"""
    
    def __init__(self, app, client: ObserverClient):
        super().__init__(app)
        self.client = client
    
    async def dispatch(self, request: Request, call_next: RequestResponseEndpoint) -> Response:
        start_time = time.time()
        
        # Process request
        response = await call_next(request)
        
        # Calculate latency
        latency = (time.time() - start_time) * 1000
        
        # Get route pattern from FastAPI
        route = request.url.path
        if request.scope.get("route"):
            route = request.scope["route"].path
        
        # Track metrics
        self.client.track(
            method=request.method,
            route=route,
            status_code=response.status_code,
            latency_ms=latency,
        )
        
        return response
