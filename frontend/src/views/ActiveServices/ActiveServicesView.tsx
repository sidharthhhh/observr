import React, { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { useUIStore } from '@/stores/uiStore';
import {
    Activity,
    Server,
    Clock,
    AlertCircle,
    CheckCircle
} from 'lucide-react';
import { ServiceDetailView } from './ServiceDetailView';
import { formatDistanceToNow } from 'date-fns';

export function ActiveServicesView() {
    const { start, end } = useTimeRangeStore();
    const { autoRefresh, refreshInterval } = useUIStore();
    const timeRange = { start, end };
    const [selectedService, setSelectedService] = useState<string | null>(null);

    const { data: services, isLoading } = useQuery({
        queryKey: ['services-status', timeRange],
        queryFn: () => api.getServicesStatus(timeRange),
        refetchInterval: autoRefresh ? refreshInterval * 1000 : false,
    });

    if (selectedService) {
        return (
            <ServiceDetailView
                serviceName={selectedService}
                onBack={() => setSelectedService(null)}
            />
        );
    }

    if (isLoading) {
        return <div className="p-8 text-center">Loading services...</div>;
    }

    return (
        <div className="space-y-8 animate-in fade-in duration-700">
            <div className="flex flex-col space-y-2">
                <h1 className="text-4xl font-extrabold tracking-tight text-gradient w-fit">
                    Active Services
                </h1>
                <p className="text-lg text-muted-foreground max-w-2xl">
                    Real-time monitoring hub. Track the pulse of your backend infrastructure with live health status and performance metrics.
                </p>
            </div>

            <div className="grid gap-6 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                {services?.map((service, index) => (
                    <div
                        key={`${service.service}-${service.environment}`}
                        onClick={() => setSelectedService(service.service)}
                        className={`
                            group relative overflow-hidden rounded-2xl p-6 cursor-pointer
                            glass-card hover:-translate-y-1 hover:shadow-2xl
                            animate-slide-up
                        `}
                        style={{ animationDelay: `${index * 100}ms` }}
                    >
                        {/* Status Glow Background */}
                        <div className={`
                            absolute -right-10 -top-10 h-32 w-32 rounded-full blur-3xl opacity-20 transition-all duration-500 group-hover:opacity-40
                            ${service.is_active ? 'bg-green-500' : 'bg-red-500'}
                        `} />

                        <div className="relative z-10 flex flex-col h-full justify-between space-y-4">
                            <div className="flex items-start justify-between">
                                <div className="space-y-1.5">
                                    <div className="flex items-center gap-2">
                                        <div className={`p-2 rounded-lg ${service.is_active ? 'bg-green-500/10 text-green-500' : 'bg-gray-500/10 text-gray-500'}`}>
                                            <Server className="h-5 w-5" />
                                        </div>
                                        <h3 className="font-bold text-lg leading-none tracking-tight">
                                            {service.service}
                                        </h3>
                                    </div>
                                    <p className="text-sm font-medium text-muted-foreground pl-11">
                                        {service.environment}
                                    </p>
                                </div>

                                <div className={`
                                    flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold border backdrop-blur-md
                                    ${service.is_active
                                        ? 'bg-green-500/10 text-green-600 border-green-500/20 dark:text-green-400'
                                        : 'bg-red-500/10 text-red-600 border-red-500/20 dark:text-red-400'}
                                `}>
                                    <span className={`relative flex h-2 w-2 mr-1`}>
                                        {service.is_active && (
                                            <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-green-400 opacity-75"></span>
                                        )}
                                        <span className={`relative inline-flex rounded-full h-2 w-2 ${service.is_active ? 'bg-green-500' : 'bg-red-500'}`}></span>
                                    </span>
                                    {service.is_active ? 'Active' : 'Inactive'}
                                </div>
                            </div>

                            <div className="space-y-3 pt-4 border-t border-border/50">
                                <div className="flex items-center justify-between text-xs text-muted-foreground font-medium">
                                    <div className="flex items-center gap-1.5">
                                        <Activity className="h-3.5 w-3.5" />
                                        <span>Status</span>
                                    </div>
                                    <span className={service.is_active ? 'text-green-500' : 'text-red-500'}>
                                        {service.is_active ? 'Processing' : 'Stopped'}
                                    </span>
                                </div>
                                <div className="flex items-center justify-between text-xs text-muted-foreground font-medium">
                                    <div className="flex items-center gap-1.5">
                                        <Clock className="h-3.5 w-3.5" />
                                        <span>Last Seen</span>
                                    </div>
                                    <span>
                                        {formatDistanceToNow(new Date(service.last_seen))} ago
                                    </span>
                                </div>
                            </div>
                        </div>

                        {/* Interactive Gradient Border */}
                        <div className="absolute inset-0 border-2 border-transparent group-hover:border-primary/10 rounded-2xl transition-all duration-300 pointer-events-none" />
                    </div>
                ))}
            </div>
        </div>
    );
}
