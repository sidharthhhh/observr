/**
 * Represents a single API request metric event
 */
export interface MetricEvent {
    service: string;
    environment: string;
    timestamp: number; // Unix nanoseconds
    latency_ms: number;
    http: {
        method: string;
        route: string;
        status_code: number;
    };
    error: {
        is_error: boolean;
        error_class?: string;
    };
}

/**
 * Thread-safe ring buffer for events
 * Drops oldest events when full (fail-open design)
 */
export class EventBuffer {
    private events: MetricEvent[] = [];
    private maxSize: number;

    constructor(maxSize: number) {
        this.maxSize = maxSize;
    }

    /**
     * Add an event to the buffer
     * If buffer is full, oldest event is dropped
     */
    add(event: MetricEvent): void {
        if (this.events.length >= this.maxSize) {
            this.events.shift(); // Remove oldest
        }
        this.events.push(event);
    }

    /**
     * Flush all buffered events and clear the buffer
     */
    flush(): MetricEvent[] {
        const events = [...this.events];
        this.events = [];
        return events;
    }

    /**
     * Get current buffer length
     */
    get length(): number {
        return this.events.length;
    }
}
