/**
 * Configuration for the Observer client
 */
export interface ObserverConfig {
    /** URL of the Observer ingestion service */
    ingestUrl: string;

    /** API key for authentication */
    apiKey: string;

    /** Name of the service being monitored */
    serviceName: string;

    /** Environment (production, staging, development, etc.) */
    environment: string;

    /** Maximum number of events to buffer (default: 1000) */
    bufferSize?: number;

    /** How often to flush buffered events in milliseconds (default: 1000) */
    flushIntervalMs?: number;

    /** Maximum number of retry attempts for failed requests (default: 3) */
    maxRetries?: number;

    /** HTTP request timeout in milliseconds (default: 5000) */
    timeoutMs?: number;

    /** Enable/disable instrumentation (default: true) */
    enabled?: boolean;

    /** Custom error handler (optional) */
    onError?: (error: Error) => void;
}

/**
 * Default configuration values
 */
export const DEFAULT_CONFIG: Partial<ObserverConfig> = {
    bufferSize: 1000,
    flushIntervalMs: 1000,
    maxRetries: 3,
    timeoutMs: 5000,
    enabled: true,
};

/**
 * Validates and normalizes configuration
 */
export function validateConfig(config: ObserverConfig): ObserverConfig {
    if (!config.ingestUrl) {
        throw new Error('Observer: ingestUrl is required');
    }
    if (!config.apiKey) {
        throw new Error('Observer: apiKey is required');
    }
    if (!config.serviceName) {
        throw new Error('Observer: serviceName is required');
    }
    if (!config.environment) {
        throw new Error('Observer: environment is required');
    }

    return {
        ...DEFAULT_CONFIG,
        ...config,
    };
}
