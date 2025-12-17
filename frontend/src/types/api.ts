/**
 * API Types - Separate module for type safety
 */

export interface TimeRange {
    start: number; // Unix timestamp in seconds
    end: number;
}

export interface OverviewMetrics {
    total_requests: number;
    error_count: number;
    error_rate: number;
    avg_latency_ms: number;
    p95_latency_ms: number;
    p99_latency_ms: number;
    requests_per_second: number;
}

export interface OverviewSeriesPoint {
    time: string;
    total_requests: number;
    error_count: number;
    avg_latency_ms: number;
}

export interface ServiceMetrics {
    service: string;
    environment: string;
    request_count: number;
    error_count: number;
    error_rate: number;
    avg_latency_ms: number;
    p95_latency_ms: number;
    p99_latency_ms: number;
}

export interface RouteMetrics {
    service: string;
    environment: string;
    route: string;
    method: string;
    request_count: number;
    error_count: number;
    error_rate: number;
    avg_latency_ms: number;
    p50_latency_ms: number;
    p95_latency_ms: number;
    p99_latency_ms: number;
}

export interface APIResponse<T> {
    success: boolean;
    message?: string;
    data?: T;
}

export interface APIError {
    code: string;
    message: string;
    details?: string;
}

export interface ServiceStatus {
    service: string;
    environment: string;
    last_seen: string;
    is_active: boolean;
}

export interface ServiceDetail {
    service: string;
    request_count: number;
    error_rate: number;
    avg_latency_ms: number;
    series: OverviewSeriesPoint[];
}
