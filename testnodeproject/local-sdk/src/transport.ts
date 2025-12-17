import axios, { AxiosInstance } from 'axios';
import { ObserverConfig } from './config';
import { EventBuffer, MetricEvent } from './buffer';

/**
 * Async transport layer for sending events to ingestion service
 */
export class Transport {
    private client: AxiosInstance;
    private config: ObserverConfig;
    private buffer: EventBuffer;
    private flushTimer: NodeJS.Timeout | null = null;

    constructor(config: ObserverConfig) {
        this.config = config;
        this.buffer = new EventBuffer(config.bufferSize || 1000);

        // Create HTTP client
        this.client = axios.create({
            baseURL: config.ingestUrl,
            timeout: config.timeoutMs || 5000,
            headers: {
                'Content-Type': 'application/json',
                'X-Observer-API-Key': config.apiKey,
            },
        });

        // Start background flusher
        this.startFlusher();
    }

    /**
     * Add an event to the buffer
     */
    push(event: MetricEvent): void {
        if (!this.config.enabled) {
            return;
        }
        this.buffer.add(event);
    }

    /**
     * Start the background flusher
     */
    private startFlusher(): void {
        this.flushTimer = setInterval(() => {
            this.flush();
        }, this.config.flushIntervalMs || 1000);

        // Prevent timer from keeping process alive
        if (this.flushTimer.unref) {
            this.flushTimer.unref();
        }
    }

    /**
     * Flush buffered events
     */
    async flush(): Promise<void> {
        const events = this.buffer.flush();
        if (events.length === 0) {
            return;
        }

        // Send events with retry logic
        for (let attempt = 0; attempt <= (this.config.maxRetries || 3); attempt++) {
            try {
                await this.sendBatch(events);
                return; // Success
            } catch (error) {
                if (attempt === this.config.maxRetries) {
                    // Final attempt failed
                    if (this.config.onError) {
                        this.config.onError(
                            error instanceof Error
                                ? error
                                : new Error(`Failed to send batch: ${error}`)
                        );
                    }
                } else {
                    // Exponential backoff
                    await this.sleep(Math.pow(2, attempt) * 100);
                }
            }
        }

        // Events are dropped after max retries (fail-open design)
    }

    /**
     * Send a batch of events
     */
    private async sendBatch(events: MetricEvent[]): Promise<void> {
        // Send events one by one (in production, you might batch them)
        for (const event of events) {
            await this.client.post('/api/v1/ingest', event);
        }
    }

    /**
     * Sleep for specified milliseconds
     */
    private sleep(ms: number): Promise<void> {
        return new Promise((resolve) => setTimeout(resolve, ms));
    }

    /**
     * Close the transport and flush remaining events
     */
    async close(): Promise<void> {
        if (this.flushTimer) {
            clearInterval(this.flushTimer);
            this.flushTimer = null;
        }

        // Final flush
        await this.flush();
    }
}
