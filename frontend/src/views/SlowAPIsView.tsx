/**
 * Slow APIs View - Slowest endpoints
 */

import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { useUIStore } from '@/stores/uiStore';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { TableRowSkeleton } from '@/components/ui/Skeleton';
import { AlertTriangle } from 'lucide-react';

export function SlowAPIsView() {
    const { start, end } = useTimeRangeStore();
    const { autoRefresh, refreshInterval } = useUIStore();

    const { data, isLoading, error } = useQuery({
        queryKey: ['slow-routes', start, end],
        queryFn: () => api.getSlowRoutes({ start, end }, 20),
        refetchInterval: autoRefresh ? refreshInterval * 1000 : false,
    });

    if (error) {
        return (
            <div className="text-center text-destructive p-8">
                Error loading slow APIs
            </div>
        );
    }

    return (
        <div className="space-y-6">
            <div className="flex items-center gap-3">
                <AlertTriangle className="h-8 w-8 text-yellow-600" />
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Slow APIs</h2>
                    <p className="text-muted-foreground">
                        Endpoints with highest P99 latency
                    </p>
                </div>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>Top 20 Slowest Endpoints</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="relative overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead className="text-xs uppercase bg-muted/50">
                                <tr>
                                    <th className="px-6 py-3 text-left">Rank</th>
                                    <th className="px-6 py-3 text-left">Method</th>
                                    <th className="px-6 py-3 text-left">Route</th>
                                    <th className="px-6 py-3 text-left">Service</th>
                                    <th className="px-6 py-3 text-right">Requests</th>
                                    <th className="px-6 py-3 text-right">Avg</th>
                                    <th className="px-6 py-3 text-right">P95</th>
                                    <th className="px-6 py-3 text-right">P99</th>
                                </tr>
                            </thead>
                            <tbody>
                                {isLoading ? (
                                    <>
                                        {[...Array(10)].map((_, i) => (
                                            <tr key={i}><td colSpan={8}><TableRowSkeleton /></td></tr>
                                        ))}
                                    </>
                                ) : data && data.length > 0 ? (
                                    data.map((route, idx) => {
                                        const severity =
                                            route.p99_latency_ms > 1000
                                                ? 'error'
                                                : route.p99_latency_ms > 500
                                                    ? 'warning'
                                                    : 'success';

                                        return (
                                            <tr
                                                key={`${route.service}-${route.route}-${idx}`}
                                                className="border-b hover:bg-muted/30"
                                            >
                                                <td className="px-6 py-4 font-bold text-muted-foreground">
                                                    #{idx + 1}
                                                </td>
                                                <td className="px-6 py-4">
                                                    <Badge
                                                        variant={
                                                            route.method === 'GET'
                                                                ? 'success'
                                                                : route.method === 'POST'
                                                                    ? 'default'
                                                                    : 'warning'
                                                        }
                                                    >
                                                        {route.method}
                                                    </Badge>
                                                </td>
                                                <td className="px-6 py-4 font-mono text-xs">
                                                    {route.route}
                                                </td>
                                                <td className="px-6 py-4">{route.service}</td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.request_count.toLocaleString()}
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.avg_latency_ms.toFixed(0)}ms
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.p95_latency_ms.toFixed(0)}ms
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    <Badge variant={severity}>
                                                        {route.p99_latency_ms.toFixed(0)}ms
                                                    </Badge>
                                                </td>
                                            </tr>
                                        );
                                    })
                                ) : (
                                    <tr>
                                        <td colSpan={8} className="px-6 py-8 text-center text-muted-foreground">
                                            No slow routes found
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                </CardContent>
            </Card>
        </div>
    );
}
