/**
 * API Client - Centralized HTTP client with axios
 * Separate module for easy debugging and testing
 */

import axios, { AxiosInstance, AxiosError } from 'axios';
import type {
    TimeRange,
    OverviewMetrics,
    OverviewSeriesPoint,
    ServiceMetrics,
    RouteMetrics,
    ServiceStatus,
    ServiceDetail,
    APIResponse,
} from '@/types/api';

import { useAuthStore } from '@/stores/authStore';

class ObserverAPI {
    private client: AxiosInstance;

    constructor(baseURL: string = '/api') {
        this.client = axios.create({
            baseURL,
            timeout: 30000,
            headers: {
                'Content-Type': 'application/json',
            },
        });

        // Request interceptor for auth token
        this.client.interceptors.request.use(
            (config) => {
                const { token } = useAuthStore.getState();
                if (token) {
                    config.headers.Authorization = `Bearer ${token}`;
                }
                return config;
            },
            (error) => {
                return Promise.reject(error);
            }
        );

        // Response interceptor for error handling
        this.client.interceptors.response.use(
            (response) => response,
            (error: AxiosError) => {
                console.error('API Error:', error);
                if (error.response?.status === 401) {
                    // Optional: Logout on 401
                    useAuthStore.getState().logout();
                }
                throw error;
            }
        );
    }

    /**
     * Get overview metrics
     */
    async getOverview(timeRange: TimeRange): Promise<OverviewMetrics> {
        const { data } = await this.client.get<APIResponse<OverviewMetrics>>(
            '/overview',
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                },
            }
        );
        return data.data!;
    }

    /**
     * Get overview series for graphs
     */
    async getOverviewSeries(timeRange: TimeRange): Promise<OverviewSeriesPoint[]> {
        const { data } = await this.client.get<APIResponse<OverviewSeriesPoint[]>>(
            '/overview/series',
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                },
            }
        );
        return data.data || [];
    }

    /**
     * Get services metrics
     */
    async getServices(timeRange: TimeRange): Promise<ServiceMetrics[]> {
        const { data } = await this.client.get<APIResponse<ServiceMetrics[]>>(
            '/services',
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                },
            }
        );
        return data.data || [];
    }

    /**
     * Get routes metrics
     */
    async getRoutes(
        timeRange: TimeRange,
        filters?: { service?: string; environment?: string; limit?: number }
    ): Promise<RouteMetrics[]> {
        const { data } = await this.client.get<APIResponse<RouteMetrics[]>>(
            '/routes',
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                    ...filters,
                },
            }
        );
        return data.data || [];
    }

    /**
     * Get slow routes
     */
    async getSlowRoutes(
        timeRange: TimeRange,
        limit: number = 20
    ): Promise<RouteMetrics[]> {
        const { data } = await this.client.get<APIResponse<RouteMetrics[]>>(
            '/slow-routes',
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                    limit,
                },
            }
        );
        return data.data || [];
    }

    /**
     * Get active services status
     */
    async getServicesStatus(timeRange: TimeRange): Promise<ServiceStatus[]> {
        const { data } = await this.client.get<APIResponse<ServiceStatus[]>>(
            '/services/status',
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                },
            }
        );
        return data.data || [];
    }

    /**
     * Get service details
     */
    async getServiceDetails(
        serviceName: string,
        timeRange: TimeRange
    ): Promise<ServiceDetail> {
        const { data } = await this.client.get<APIResponse<ServiceDetail>>(
            `/services/${serviceName}/details`,
            {
                params: {
                    start: timeRange.start,
                    end: timeRange.end,
                },
            }
        );
        return data.data!;
    }
}

// Export singleton instance
export const api = new ObserverAPI();
