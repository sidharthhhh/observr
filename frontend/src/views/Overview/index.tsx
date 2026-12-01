/**
 * Overview View - Global metrics dashboard
 * Separate module for overview feature
 */

import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { useUIStore } from '@/stores/uiStore';
import { MetricCard } from '@/components/MetricCard';
import { Activity, AlertCircle, Clock, TrendingUp, Server } from 'lucide-react';
import { TrafficChart } from './TrafficChart';

export function OverviewView() {
    const { start, end } = useTimeRangeStore();
    const { autoRefresh, refreshInterval } = useUIStore();
    const refetchInterval = autoRefresh ? refreshInterval * 1000 : false;

    // Fetch summary metrics
    const { data: summaryData, isLoading: summaryLoading } = useQuery({
        queryKey: ['overview_summary', start, end],
        queryFn: () => api.getOverview({ start, end }),
        refetchInterval,
    });

    // Fetch time-series data for chart
    const { data: seriesData, isLoading: seriesLoading } = useQuery({
        queryKey: ['overview_series', start, end],
        queryFn: () => api.getOverviewSeries({ start, end }),
        refetchInterval,
    });

    return (
        <div className="space-y-6 animate-in fade-in duration-500">
            <div className="flex items-center gap-3">
                <div className="p-2 bg-primary/10 rounded-lg">
                    <Activity className="h-6 w-6 text-primary" />
                </div>
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Overview</h2>
                    <p className="text-muted-foreground">
                        Global API metrics across all services
                    </p>
                </div>
            </div>

            {/* Main Traffic Chart */}
            <div className="grid grid-cols-1">
                <TrafficChart
                    data={seriesData || []}
                    loading={seriesLoading}
                />
            </div>

            <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
                <MetricCard
                    title="Total Requests"
                    value={summaryData?.total_requests.toLocaleString() || '0'}
                    subtitle={`${summaryData?.requests_per_second.toFixed(2) || '0'} req/s`}
                    loading={summaryLoading}
                    Icon={Server}
                />

                <MetricCard
                    title="Error Rate"
                    value={summaryData ? `${(summaryData.error_rate * 100).toFixed(2)}%` : '0%'}
                    subtitle={`${summaryData?.error_count.toLocaleString() || '0'} errors`}
                    loading={summaryLoading}
                    Icon={AlertCircle}
                    trend={
                        summaryData && summaryData.error_rate > 0.05
                            ? 'up'
                            : summaryData && summaryData.error_rate < 0.01
                                ? 'down'
                                : 'neutral'
                    }
                />

                <MetricCard
                    title="Avg Latency"
                    value={summaryData ? `${summaryData.avg_latency_ms.toFixed(0)}ms` : '0ms'}
                    subtitle="Average response time"
                    loading={summaryLoading}
                    Icon={Clock}
                />

                <MetricCard
                    title="P95 Latency"
                    value={summaryData ? `${summaryData.p95_latency_ms.toFixed(0)}ms` : '0ms'}
                    subtitle="95th percentile"
                    loading={summaryLoading}
                    Icon={TrendingUp}
                />
            </div>

            {summaryData && (
                <div className="grid gap-4 md:grid-cols-2">
                    <div className="rounded-lg border bg-card p-6">
                        <h3 className="text-lg font-semibold mb-4">Latency Percentiles</h3>
                        <div className="space-y-3">
                            <div className="flex justify-between items-center">
                                <span className="text-sm text-muted-foreground">Average</span>
                                <span className="font-semibold">
                                    {summaryData.avg_latency_ms.toFixed(2)}ms
                                </span>
                            </div>
                            <div className="flex justify-between items-center">
                                <span className="text-sm text-muted-foreground">P95</span>
                                <span className="font-semibold">
                                    {summaryData.p95_latency_ms.toFixed(2)}ms
                                </span>
                            </div>
                            <div className="flex justify-between items-center">
                                <span className="text-sm text-muted-foreground">P99</span>
                                <span className="font-semibold">
                                    {summaryData.p99_latency_ms.toFixed(2)}ms
                                </span>
                            </div>
                        </div>
                    </div>

                    <div className="rounded-lg border bg-card p-6">
                        <h3 className="text-lg font-semibold mb-4">Request Volume</h3>
                        <div className="space-y-3">
                            <div className="flex justify-between items-center">
                                <span className="text-sm text-muted-foreground">
                                    Total Requests
                                </span>
                                <span className="font-semibold">
                                    {summaryData.total_requests.toLocaleString()}
                                </span>
                            </div>
                            <div className="flex justify-between items-center">
                                <span className="text-sm text-muted-foreground">
                                    Requests/Second
                                </span>
                                <span className="font-semibold">
                                    {summaryData.requests_per_second.toFixed(2)}
                                </span>
                            </div>
                            <div className="flex justify-between items-center">
                                <span className="text-sm text-muted-foreground">
                                    Success Rate
                                </span>
                                <span className="font-semibold text-green-600 dark:text-green-400">
                                    {((1 - summaryData.error_rate) * 100).toFixed(2)}%
                                </span>
                            </div>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}
