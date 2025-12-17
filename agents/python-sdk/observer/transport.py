"""Async transport layer for sending events"""

import time
import asyncio
from threading import Thread, Event
from typing import List
import httpx

from .config import ObserverConfig
from .buffer import EventBuffer, MetricEvent


class Transport:
    """Async transport layer for sending events to ingestion service"""
    
    def __init__(self, config: ObserverConfig):
        self.config = config
        self.buffer = EventBuffer(config.buffer_size)
        self.stop_event = Event()
        self.flush_thread: Thread | None = None
        
        # Create HTTP client
        self.client = httpx.Client(
            base_url=config.ingest_url,
            timeout=config.timeout_seconds,
            headers={
                "Content-Type": "application/json",
                "X-Observer-API-Key": config.api_key,
            },
        )
        
        # Start background flusher
        self._start_flusher()
    
    def push(self, event: MetricEvent) -> None:
        """Add an event to the buffer"""
        if not self.config.enabled:
            return
        self.buffer.add(event)
    
    def _start_flusher(self) -> None:
        """Start the background flusher thread"""
        self.flush_thread = Thread(target=self._flusher, daemon=True)
        self.flush_thread.start()
    
    def _flusher(self) -> None:
        """Background thread that periodically flushes events"""
        while not self.stop_event.is_set():
            time.sleep(self.config.flush_interval_seconds)
            self.flush()
    
    def flush(self) -> None:
        """Flush buffered events"""
        events = self.buffer.flush()
        if not events:
            return
        
        # Send events with retry logic
        for attempt in range(self.config.max_retries + 1):
            try:
                self._send_batch(events)
                return  # Success
            except Exception as e:
                if attempt == self.config.max_retries:
                    # Final attempt failed
                    if self.config.on_error:
                        self.config.on_error(e)
                else:
                    # Exponential backoff
                    time.sleep((2 ** attempt) * 0.1)
        
        # Events are dropped after max retries (fail-open design)
    
    def _send_batch(self, events: List[MetricEvent]) -> None:
        """Send a batch of events"""
        for event in events:
            response = self.client.post(
                "/api/v1/ingest",
                json=event.to_dict(),
            )
            response.raise_for_status()
    
    def close(self) -> None:
        """Close the transport and flush remaining events"""
        self.stop_event.set()
        if self.flush_thread:
            self.flush_thread.join(timeout=5)
        
        # Final flush
        self.flush()
        
        # Close HTTP client
        self.client.close()
