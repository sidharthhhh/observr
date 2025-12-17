
import React from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/Card';
import { Badge } from '@/components/ui/Badge';
import { Activity, CheckCircle, AlertTriangle, XCircle } from 'lucide-react';
import { ServiceMetrics } from '@/types/api';

interface HealthMatrixProps {
    services: ServiceMetrics[];
}

export function HealthMatrix({ services }: HealthMatrixProps) {
    // Group services by name
    const servicesByName = React.useMemo(() => {
        const grouped: Record<string, Record<string, ServiceMetrics>> = {};
        const environments = new Set<string>();

        services.forEach(s => {
            if (!grouped[s.service]) {
                grouped[s.service] = {};
            }
            grouped[s.service][s.environment] = s;
            environments.add(s.environment);
        });

        return { grouped, environments: Array.from(environments).sort() };
    }, [services]);

    const getStatusColor = (metrics: ServiceMetrics) => {
        if (metrics.error_rate > 0.05) return 'bg-red-500 hover:bg-red-600';
        if (metrics.error_rate > 0.01) return 'bg-yellow-500 hover:bg-yellow-600';
        return 'bg-green-500 hover:bg-green-600';
    };

    const getStatusIcon = (metrics: ServiceMetrics) => {
        if (metrics.error_rate > 0.05) return <XCircle className="h-4 w-4 text-white" />;
        if (metrics.error_rate > 0.01) return <AlertTriangle className="h-4 w-4 text-white" />;
        return <CheckCircle className="h-4 w-4 text-white" />;
    };

    return (
        <Card className="col-span-1 border-none shadow-none bg-transparent">
            <CardHeader className="px-0 pt-0">
                <div className="flex items-center gap-2 mb-2">
                    <Activity className="h-5 w-5 text-muted-foreground" />
                    <CardTitle className="text-lg font-semibold">Health Matrix</CardTitle>
                </div>
            </CardHeader>
            <CardContent className="px-0">
                <div className="overflow-x-auto">
                    <table className="w-full border-collapse">
                        <thead>
                            <tr>
                                <th className="text-left py-2 px-3 text-sm font-medium text-muted-foreground bg-muted/30 rounded-tl-lg">Service</th>
                                {servicesByName.environments.map(env => (
                                    <th key={env} className="text-center py-2 px-3 text-sm font-medium text-muted-foreground bg-muted/30 capitalize">
                                        {env}
                                    </th>
                                ))}
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-border/50">
                            {Object.entries(servicesByName.grouped).map(([serviceName, envs]) => (
                                <tr key={serviceName} className="group hover:bg-muted/10 transition-colors">
                                    <td className="py-3 px-3 text-sm font-medium">{serviceName}</td>
                                    {servicesByName.environments.map(env => {
                                        const metrics = envs[env];
                                        return (
                                            <td key={env} className="py-3 px-3 text-center">
                                                {metrics ? (
                                                    <div
                                                        className={`inline-flex items-center justify-center p-2 rounded-md shadow-sm transition-all ${getStatusColor(metrics)} w-full max-w-[120px] mx-auto`}
                                                        title={`Error Rate: ${(metrics.error_rate * 100).toFixed(2)}% | Latency: ${metrics.avg_latency_ms.toFixed(0)}ms`}
                                                    >
                                                        <div className="flex items-center gap-2">
                                                            {getStatusIcon(metrics)}
                                                            <span className="text-xs font-bold text-white">
                                                                {(metrics.error_rate * 100).toFixed(1)}%
                                                            </span>
                                                        </div>
                                                    </div>
                                                ) : (
                                                    <span className="text-muted-foreground text-xs">-</span>
                                                )}
                                            </td>
                                        );
                                    })}
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            </CardContent>
        </Card>
    );
}
