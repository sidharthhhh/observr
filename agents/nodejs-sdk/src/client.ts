import { ObserverConfig, validateConfig } from './config';
import { Transport } from './transport';
import { MetricEvent } from './buffer';
import { RouteNormalizer } from './normalizer';

/**
 * Main Observer client
 */
export class ObserverClient {
    private config: ObserverConfig;
    private transport: Transport;
    private normalizer: RouteNormalizer;

    constructor(config: ObserverConfig) {
        this.config = validateConfig(config);
        this.transport = new Transport(this.config);
        this.normalizer = new RouteNormalizer();
    }

    /**
     * Track an API request metric
     */
    track(
        method: string,
        route: string,
        statusCode: number,
        latencyMs: number
    ): void {
        if (!this.config.enabled) {
            return;
        }

        // Normalize route
        const normalizedRoute = this.normalizer.normalize(route);

        // Create event
        const event: MetricEvent = {
            service: this.config.serviceName,
            environment: this.config.environment,
            timestamp: Date.now() * 1000000, // Convert to nanoseconds
            latency_ms: latencyMs,
            http: {
                method: method.toUpperCase(),
                route: normalizedRoute,
                status_code: statusCode,
            },
            error: {
                is_error: statusCode >= 400,
            },
        };

        // Push to transport
        this.transport.push(event);
    }

    /**
     * Track an API request metric with error information
     */
    trackWithError(
        method: string,
        route: string,
        statusCode: number,
        latencyMs: number,
        errorClass?: string
    ): void {
        if (!this.config.enabled) {
            return;
        }

        // Normalize route
        const normalizedRoute = this.normalizer.normalize(route);

        // Create event
        const event: MetricEvent = {
            service: this.config.serviceName,
            environment: this.config.environment,
            timestamp: Date.now() * 1000000,
            latency_ms: latencyMs,
            http: {
                method: method.toUpperCase(),
                route: normalizedRoute,
                status_code: statusCode,
            },
            error: {
                is_error: statusCode >= 400,
                error_class: errorClass,
            },
        };

        // Push to transport
        this.transport.push(event);
    }

    /**
     * Manually flush buffered events
     */
    async flush(): Promise<void> {
        await this.transport.flush();
    }

    /**
     * Close the client and flush remaining events
     */
    async close(): Promise<void> {
        await this.transport.close();
    }
}
