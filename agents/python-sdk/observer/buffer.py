"""Event buffer for storing metrics"""

from typing import List, Dict, Any
from threading import Lock


class MetricEvent:
    """Represents a single API request metric event"""
    
    def __init__(
        self,
        service: str,
        environment: str,
        timestamp: int,
        latency_ms: float,
        method: str,
        route: str,
        status_code: int,
        is_error: bool,
        error_class: str = ""
    ):
        self.service = service
        self.environment = environment
        self.timestamp = timestamp
        self.latency_ms = latency_ms
        self.method = method
        self.route = route
        self.status_code = status_code
        self.is_error = is_error
        self.error_class = error_class
    
    def to_dict(self) -> Dict[str, Any]:
        """Convert event to dictionary for JSON serialization"""
        return {
            "service": self.service,
            "environment": self.environment,
            "timestamp": self.timestamp,
            "latency_ms": self.latency_ms,
            "http": {
                "method": self.method,
                "route": self.route,
                "status_code": self.status_code,
            },
            "error": {
                "is_error": self.is_error,
                "error_class": self.error_class,
            },
        }


class EventBuffer:
    """Thread-safe ring buffer for events"""
    
    def __init__(self, max_size: int):
        self.max_size = max_size
        self.events: List[MetricEvent] = []
        self.lock = Lock()
    
    def add(self, event: MetricEvent) -> None:
        """Add an event to the buffer, dropping oldest if full"""
        with self.lock:
            if len(self.events) >= self.max_size:
                self.events.pop(0)  # Remove oldest
            self.events.append(event)
    
    def flush(self) -> List[MetricEvent]:
        """Flush all buffered events and clear the buffer"""
        with self.lock:
            events = self.events[:]
            self.events = []
            return events
    
    def __len__(self) -> int:
        """Get current buffer length"""
        with self.lock:
            return len(self.events)
