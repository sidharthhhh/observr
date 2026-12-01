/**
 * Services View - Service-level metrics
 */

import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { useUIStore } from '@/stores/uiStore';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { TableRowSkeleton } from '@/components/ui/Skeleton';
import { Server } from 'lucide-react';
import { HealthMatrix } from './HealthMatrix';

export function ServicesView() {
    const { start, end } = useTimeRangeStore();
    const { autoRefresh, refreshInterval } = useUIStore();

    const { data: services, isLoading, error } = useQuery({
        queryKey: ['services', start, end],
        queryFn: () => api.getServices({ start, end }),
        refetchInterval: autoRefresh ? refreshInterval * 1000 : false,
    });

    if (error) {
        return (
            <div className="text-center text-destructive p-8">
                Error loading services
            </div>
        );
    }

    return (
        <div className="space-y-8 animate-in fade-in duration-500">
            <div className="flex items-center gap-3">
                <div className="p-2 bg-primary/10 rounded-lg">
                    <Server className="h-6 w-6 text-primary" />
                </div>
                <div>
                    <h2 className="text-3xl font-bold tracking-tight">Services</h2>
                    <p className="text-muted-foreground">
                        Real-time performance metrics across all services and environments
                    </p>
                </div>
            </div>

            {/* Health Matrix Visualization */}
            {!isLoading && services && services.length > 0 && (
                <div className="grid grid-cols-1 gap-6">
                    <HealthMatrix services={services} />
                </div>
            )}

            <Card>
                <CardHeader>
                    <CardTitle>Detailed Metrics</CardTitle>
                </CardHeader>
                <CardContent>
                    <div className="relative overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead className="text-xs uppercase bg-muted/50 text-muted-foreground font-semibold">
                                <tr>
                                    <th className="px-6 py-3 text-left">Service</th>
                                    <th className="px-6 py-3 text-left">Environment</th>
                                    <th className="px-6 py-3 text-right">Requests</th>
                                    <th className="px-6 py-3 text-right">Error Rate</th>
                                    <th className="px-6 py-3 text-right">Avg Latency</th>
                                    <th className="px-6 py-3 text-right">P95</th>
                                    <th className="px-6 py-3 text-right">P99</th>
                                </tr>
                            </thead>
                            <tbody>
                                {isLoading ? (
                                    <>
                                        {[...Array(5)].map((_, i) => (
                                            <tr key={i}><td colSpan={7}><TableRowSkeleton /></td></tr>
                                        ))}
                                    </>
                                ) : services && services.length > 0 ? (
                                    services.map((service, idx) => (
                                        <tr
                                            key={`${service.service}-${service.environment}-${idx}`}
                                            className="border-b hover:bg-muted/30 transition-colors"
                                        >
                                            <td className="px-6 py-4 font-medium">
                                                {service.service}
                                            </td>
                                            <td className="px-6 py-4">
                                                <Badge
                                                    variant={
                                                        service.environment === 'production'
                                                            ? 'error'
                                                            : service.environment === 'staging'
                                                                ? 'warning'
                                                                : 'secondary'
                                                    }
                                                >
                                                    {service.environment}
                                                </Badge>
                                            </td>
                                            <td className="px-6 py-4 text-right font-mono text-muted-foreground">
                                                {service.request_count.toLocaleString()}
                                            </td>
                                            <td className="px-6 py-4 text-right">
                                                <span
                                                    className={`inline-flex items-center px-2 py-0.5 rounded text-xs font-semibold
                                                        ${service.error_rate > 0.05
                                                            ? 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-400'
                                                            : service.error_rate > 0.01
                                                                ? 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900/30 dark:text-yellow-400'
                                                                : 'bg-green-100 text-green-800 dark:bg-green-900/30 dark:text-green-400'
                                                        }`}
                                                >
                                                    {(service.error_rate * 100).toFixed(2)}%
                                                </span>
                                            </td>
                                            <td className="px-6 py-4 text-right font-mono">
                                                {service.avg_latency_ms.toFixed(0)}ms
                                            </td>
                                            <td className="px-6 py-4 text-right font-mono text-muted-foreground">
                                                {service.p95_latency_ms.toFixed(0)}ms
                                            </td>
                                            <td className="px-6 py-4 text-right font-mono text-muted-foreground">
                                                {service.p99_latency_ms.toFixed(0)}ms
                                            </td>
                                        </tr>
                                    ))
                                ) : (
                                    <tr>
                                        <td colSpan={7} className="px-6 py-12 text-center text-muted-foreground">
                                            No services found for the selected time range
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
