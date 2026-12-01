import React from 'react';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { ArrowLeft, Zap, AlertTriangle, Timer } from 'lucide-react';
import { Button } from '@/components/ui/Button';
import {
    AreaChart,
    Area,
    XAxis,
    YAxis,
    CartesianGrid,
    Tooltip,
    ResponsiveContainer,
    LineChart,
    Line,
} from 'recharts';
import { format } from 'date-fns';

interface ServiceDetailViewProps {
    serviceName: string;
    onBack: () => void;
}

export function ServiceDetailView({ serviceName, onBack }: ServiceDetailViewProps) {
    const { start, end } = useTimeRangeStore();
    const timeRange = { start, end };

    const { data: detail, isLoading } = useQuery({
        queryKey: ['service-details', serviceName, timeRange],
        queryFn: () => api.getServiceDetails(serviceName, timeRange),
        refetchInterval: 15000,
    });

    if (isLoading) {
        return <div className="p-8 text-center animate-pulse">Loading detailed metrics...</div>;
    }

    if (!detail) {
        return <div className="p-8 text-center text-red-500">Failed to load service details</div>;
    }

    const CustomTooltip = ({ active, payload, label }: any) => {
        if (active && payload && payload.length) {
            return (
                <div className="bg-popover border text-popover-foreground p-3 rounded-lg shadow-lg text-sm">
                    <p className="font-medium mb-1">{format(new Date(label), 'HH:mm')}</p>
                    {payload.map((entry: any) => (
                        <p key={entry.name} style={{ color: entry.color }}>
                            {entry.name}: {entry.value.toFixed(2)}
                        </p>
                    ))}
                </div>
            );
        }
        return null;
    };

    return (
        <div className="space-y-8 animate-in slide-in-from-right-8 duration-700">
            {/* Header */}
            <div className="flex items-center gap-4">
                <Button
                    variant="ghost"
                    size="icon"
                    onClick={onBack}
                    className="hover:bg-white/10"
                >
                    <ArrowLeft className="h-6 w-6" />
                </Button>
                <div>
                    <h1 className="text-4xl font-extrabold tracking-tight text-gradient">{detail.service}</h1>
                    <p className="text-muted-foreground mt-1">Detailed performance analytics & health metrics</p>
                </div>
            </div>

            {/* KPI Cards */}
            <div className="grid gap-6 md:grid-cols-3">
                <div className="glass-card relative overflow-hidden rounded-2xl p-6 hover:-translate-y-1 transition-transform">
                    <div className="relative z-10">
                        <div className="flex flex-row items-center justify-between space-y-0 pb-2">
                            <h3 className="tracking-tight text-sm font-medium text-muted-foreground">Total Requests</h3>
                        </div>
                        <div className="text-3xl font-bold mt-2">{detail.request_count.toLocaleString()}</div>
                        <p className="text-xs text-muted-foreground mt-1">Selected time window</p>
                    </div>
                    <Zap className="absolute -right-4 -bottom-4 h-32 w-32 text-yellow-500/10 rotate-12" />
                </div>

                <div className="glass-card relative overflow-hidden rounded-2xl p-6 hover:-translate-y-1 transition-transform">
                    <div className="relative z-10">
                        <div className="flex flex-row items-center justify-between space-y-0 pb-2">
                            <h3 className="tracking-tight text-sm font-medium text-muted-foreground">Avg Latency</h3>
                        </div>
                        <div className="text-3xl font-bold mt-2">{detail.avg_latency_ms.toFixed(0)} <span className="text-lg font-normal text-muted-foreground">ms</span></div>
                        <p className="text-xs text-muted-foreground mt-1">Response time</p>
                    </div>
                    <Timer className="absolute -right-4 -bottom-4 h-32 w-32 text-blue-500/10 rotate-12" />
                </div>

                <div className="glass-card relative overflow-hidden rounded-2xl p-6 hover:-translate-y-1 transition-transform">
                    <div className="relative z-10">
                        <div className="flex flex-row items-center justify-between space-y-0 pb-2">
                            <h3 className="tracking-tight text-sm font-medium text-muted-foreground">Error Rate</h3>
                        </div>
                        <div className={`text-3xl font-bold mt-2 ${detail.error_rate > 0.01 ? 'text-red-500' : 'text-green-500'}`}>
                            {(detail.error_rate * 100).toFixed(2)}%
                        </div>
                        <p className="text-xs text-muted-foreground mt-1">Failed requests</p>
                    </div>
                    <AlertTriangle className={`absolute -right-4 -bottom-4 h-32 w-32 rotate-12 ${detail.error_rate > 0.01 ? 'text-red-500/10' : 'text-green-500/10'}`} />
                </div>
            </div>

            {/* Charts Section */}
            <div className="grid gap-6 md:grid-cols-2">
                {/* Traffic Chart */}
                <div className="glass-card col-span-1 rounded-2xl p-6">
                    <h3 className="font-bold text-lg mb-6 flex items-center gap-2">
                        <Zap className="h-5 w-5 text-yellow-500" /> Traffic Volume
                    </h3>
                    <div className="h-[350px] w-full">
                        <ResponsiveContainer width="100%" height="100%">
                            <AreaChart data={detail.series}>
                                <defs>
                                    <linearGradient id="colorRequests" x1="0" y1="0" x2="0" y2="1">
                                        <stop offset="5%" stopColor="#f59e0b" stopOpacity={0.4} />
                                        <stop offset="95%" stopColor="#f59e0b" stopOpacity={0} />
                                    </linearGradient>
                                </defs>
                                <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="rgba(255,255,255,0.1)" />
                                <XAxis
                                    dataKey="time"
                                    tickFormatter={(str) => format(new Date(str), 'HH:mm')}
                                    stroke="hsl(var(--muted-foreground))"
                                    fontSize={12}
                                    tickLine={false}
                                    axisLine={false}
                                    dy={10}
                                />
                                <YAxis
                                    stroke="hsl(var(--muted-foreground))"
                                    fontSize={12}
                                    tickLine={false}
                                    axisLine={false}
                                    dx={-10}
                                />
                                <Tooltip content={<CustomTooltip />} cursor={{ stroke: 'rgba(255,255,255,0.2)' }} />
                                <Area
                                    name="Requests"
                                    type="monotone"
                                    dataKey="total_requests"
                                    stroke="#f59e0b"
                                    strokeWidth={3}
                                    fillOpacity={1}
                                    fill="url(#colorRequests)"
                                />
                            </AreaChart>
                        </ResponsiveContainer>
                    </div>
                </div>

                {/* Latency Chart */}
                <div className="glass-card col-span-1 rounded-2xl p-6">
                    <h3 className="font-bold text-lg mb-6 flex items-center gap-2">
                        <Timer className="h-5 w-5 text-blue-500" /> Latency Trend
                    </h3>
                    <div className="h-[350px] w-full">
                        <ResponsiveContainer width="100%" height="100%">
                            <LineChart data={detail.series}>
                                <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="rgba(255,255,255,0.1)" />
                                <XAxis
                                    dataKey="time"
                                    tickFormatter={(str) => format(new Date(str), 'HH:mm')}
                                    stroke="hsl(var(--muted-foreground))"
                                    fontSize={12}
                                    tickLine={false}
                                    axisLine={false}
                                    dy={10}
                                />
                                <YAxis
                                    stroke="hsl(var(--muted-foreground))"
                                    fontSize={12}
                                    tickLine={false}
                                    axisLine={false}
                                    dx={-10}
                                />
                                <Tooltip content={<CustomTooltip />} cursor={{ stroke: 'rgba(255,255,255,0.2)' }} />
                                <Line
                                    name="Avg Latency (ms)"
                                    type="monotone"
                                    dataKey="avg_latency_ms"
                                    stroke="#3b82f6"
                                    strokeWidth={3}
                                    dot={false}
                                    activeDot={{ r: 6, strokeWidth: 0, fill: '#3b82f6' }}
                                />
                            </LineChart>
                        </ResponsiveContainer>
                    </div>
                </div>
            </div>
        </div>
    );
}
