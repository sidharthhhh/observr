"""Main Observer client"""

import time
from .config import ObserverConfig
from .transport import Transport
from .buffer import MetricEvent
from .normalizer import RouteNormalizer


class ObserverClient:
    """Main Observer client for tracking API metrics"""
    
    def __init__(self, config: ObserverConfig):
        config.validate()
        self.config = config
        self.transport = Transport(config)
        self.normalizer = RouteNormalizer()
    
    def track(
        self,
        method: str,
        route: str,
        status_code: int,
        latency_ms: float
    ) -> None:
        """Track an API request metric"""
        if not self.config.enabled:
            return
        
        # Normalize route
        normalized_route = self.normalizer.normalize(route)
        
        # Create event
        event = MetricEvent(
            service=self.config.service_name,
            environment=self.config.environment,
            timestamp=int(time.time() * 1_000_000_000),  # Nanoseconds
            latency_ms=latency_ms,
            method=method.upper(),
            route=normalized_route,
            status_code=status_code,
            is_error=status_code >= 400,
        )
        
        # Push to transport
        self.transport.push(event)
    
    def track_with_error(
        self,
        method: str,
        route: str,
        status_code: int,
        latency_ms: float,
        error_class: str = ""
    ) -> None:
        """Track an API request metric with error information"""
        if not self.config.enabled:
            return
        
        # Normalize route
        normalized_route = self.normalizer.normalize(route)
        
        # Create event
        event = MetricEvent(
            service=self.config.service_name,
            environment=self.config.environment,
            timestamp=int(time.time() * 1_000_000_000),
            latency_ms=latency_ms,
            method=method.upper(),
            route=normalized_route,
            status_code=status_code,
            is_error=status_code >= 400,
            error_class=error_class,
        )
        
        # Push to transport
        self.transport.push(event)
    
    def flush(self) -> None:
        """Manually flush buffered events"""
        self.transport.flush()
    
    def close(self) -> None:
        """Close the client and flush remaining events"""
        self.transport.close()
    
    def __enter__(self):
        """Context manager support"""
        return self
    
    def __exit__(self, exc_type, exc_val, exc_tb):
        """Context manager cleanup"""
        self.close()
