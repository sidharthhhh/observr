"""Configuration for Observer client"""

from dataclasses import dataclass
from typing import Optional, Callable


@dataclass
class ObserverConfig:
    """Configuration for the Observer client"""
    
    # Required fields
    ingest_url: str
    api_key: str
    service_name: str
    environment: str
    
    # Optional fields with defaults
    buffer_size: int = 1000
    flush_interval_seconds: float = 1.0
    max_retries: int = 3
    timeout_seconds: float = 5.0
    enabled: bool = True
    on_error: Optional[Callable[[Exception], None]] = None
    
    def validate(self) -> None:
        """Validate configuration"""
        if not self.ingest_url:
            raise ValueError("Observer: ingest_url is required")
        if not self.api_key:
            raise ValueError("Observer: api_key is required")
        if not self.service_name:
            raise ValueError("Observer: service_name is required")
        if not self.environment:
            raise ValueError("Observer: environment is required")
        
        if self.buffer_size <= 0:
            self.buffer_size = 1000
        if self.flush_interval_seconds <= 0:
            self.flush_interval_seconds = 1.0
        if self.max_retries < 0:
            self.max_retries = 3
        if self.timeout_seconds <= 0:
            self.timeout_seconds = 5.0
