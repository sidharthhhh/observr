/**
 * Routes View - Route-level metrics with filtering
 */

import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { useUIStore } from '@/stores/uiStore';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { TableRowSkeleton } from '@/components/ui/Skeleton';
import { Route } from 'lucide-react';

export function RoutesView() {
    const { start, end } = useTimeRangeStore();
    const { autoRefresh, refreshInterval } = useUIStore();
    const [limit] = useState(100);

    const { data, isLoading, error } = useQuery({
        queryKey: ['routes', start, end, limit],
        queryFn: () => api.getRoutes({ start, end }, { limit }),
        refetchInterval: autoRefresh ? refreshInterval * 1000 : false,
    });

    if (error) {
        return (
            <div className="text-center text-destructive p-8">
                Error loading routes
            </div>
        );
    }

    return (
        <div className="space-y-6">
            <div className="flex items-center gap-3">
                <Route className="h-8 w-8" />
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Routes</h2>
                    <p className="text-muted-foreground">
                        Performance metrics by API route
                    </p>
                </div>
            </div>

            <Card>
                <CardHeader>
                    <CardTitle>All Routes (Top {limit})</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="relative overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead className="text-xs uppercase bg-muted/50">
                                <tr>
                                    <th className="px-6 py-3 text-left">Method</th>
                                    <th className="px-6 py-3 text-left">Route</th>
                                    <th className="px-6 py-3 text-left">Service</th>
                                    <th className="px-6 py-3 text-right">Requests</th>
                                    <th className="px-6 py-3 text-right">Error Rate</th>
                                    <th className="px-6 py-3 text-right">P50</th>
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
                                        const methodColor =
                                            route.method === 'GET'
                                                ? 'success'
                                                : route.method === 'POST'
                                                    ? 'default'
                                                    : route.method === 'DELETE'
                                                        ? 'error'
                                                        : 'warning';

                                        return (
                                            <tr
                                                key={`${route.service}-${route.route}-${route.method}-${idx}`}
                                                className="border-b hover:bg-muted/30"
                                            >
                                                <td className="px-6 py-4">
                                                    <Badge variant={methodColor}>{route.method}</Badge>
                                                </td>
                                                <td className="px-6 py-4 font-mono text-xs">
                                                    {route.route}
                                                </td>
                                                <td className="px-6 py-4">{route.service}</td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.request_count.toLocaleString()}
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    <span
                                                        className={
                                                            route.error_rate > 0.05
                                                                ? 'text-red-600 dark:text-red-400'
                                                                : route.error_rate > 0.01
                                                                    ? 'text-yellow-600 dark:text-yellow-400'
                                                                    : 'text-green-600 dark:text-green-400'
                                                        }
                                                    >
                                                        {(route.error_rate * 100).toFixed(2)}%
                                                    </span>
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.p50_latency_ms.toFixed(0)}ms
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.p95_latency_ms.toFixed(0)}ms
                                                </td>
                                                <td className="px-6 py-4 text-right">
                                                    {route.p99_latency_ms.toFixed(0)}ms
                                                </td>
                                            </tr>
                                        );
                                    })
                                ) : (
                                    <tr>
                                        <td colSpan={8} className="px-6 py-8 text-center text-muted-foreground">
                                            No routes found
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
