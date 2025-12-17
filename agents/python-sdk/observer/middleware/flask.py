"""Flask-specific middleware"""

import time
from flask import Flask, request, g
from observer.client import ObserverClient


def observer_flask_middleware(app: Flask, client: ObserverClient) -> Flask:
    """Add Observer middleware to Flask app"""
    
    @app.before_request
    def before_request():
        g.start_time = time.time()
    
    @app.after_request
    def after_request(response):
        if hasattr(g, 'start_time'):
            latency = (time.time() - g.start_time) * 1000
            
            # Get route pattern from Flask
            route = request.url_rule.rule if request.url_rule else request.path
            
            # Track metrics
            client.track(
                method=request.method,
                route=route,
                status_code=response.status_code,
                latency_ms=latency,
            )
        
        return response
    
    return app
