
import React from 'react';
import {
    AreaChart,
    Area,
    XAxis,
    YAxis,
    CartesianGrid,
    Tooltip,
    ResponsiveContainer,
    Line,
    ComposedChart,
    Bar
} from 'recharts';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/Card';
import { OverviewSeriesPoint } from '@/types/api';
import { format } from 'date-fns';

interface TrafficChartProps {
    data: OverviewSeriesPoint[];
    loading?: boolean;
}

export function TrafficChart({ data, loading }: TrafficChartProps) {
    if (loading) {
        return (
            <Card className="col-span-1 md:col-span-2 lg:col-span-4 h-[400px]">
                <CardHeader>
                    <CardTitle>Traffic Overview</CardTitle>
                </CardHeader>
                <CardContent className="h-[300px] flex items-center justify-center">
                    <div className="animate-pulse w-full h-full bg-muted/20 rounded-md" />
                </CardContent>
            </Card>
        );
    }

    const formattedData = data.map(point => ({
        ...point,
        formattedTime: format(new Date(point.time), 'HH:mm'),
        fullTime: format(new Date(point.time), 'yyyy-MM-dd HH:mm:ss'),
    }));

    return (
        <Card className="col-span-1 md:col-span-2 lg:col-span-4">
            <CardHeader>
                <CardTitle>Traffic & Latency Trend</CardTitle>
            </CardHeader>
            <CardContent>
                <div className="h-[350px] w-full">
                    <ResponsiveContainer width="100%" height="100%">
                        <ComposedChart
                            data={formattedData}
                            margin={{ top: 10, right: 30, left: 0, bottom: 0 }}
                        >
                            <defs>
                                <linearGradient id="colorRequests" x1="0" y1="0" x2="0" y2="1">
                                    <stop offset="5%" stopColor="#3b82f6" stopOpacity={0.8} />
                                    <stop offset="95%" stopColor="#3b82f6" stopOpacity={0} />
                                </linearGradient>
                            </defs>
                            <CartesianGrid strokeDasharray="3 3" vertical={false} className="stroke-muted" />
                            <XAxis
                                dataKey="formattedTime"
                                stroke="#888888"
                                fontSize={12}
                                tickLine={false}
                                axisLine={false}
                            />
                            <YAxis
                                yAxisId="left"
                                stroke="#888888"
                                fontSize={12}
                                tickLine={false}
                                axisLine={false}
                                label={{ value: 'Requests', angle: -90, position: 'insideLeft', offset: 10 }}
                            />
                            <YAxis
                                yAxisId="right"
                                orientation="right"
                                stroke="#888888"
                                fontSize={12}
                                tickLine={false}
                                axisLine={false}
                                unit="ms"
                                label={{ value: 'Latency (ms)', angle: 90, position: 'insideRight', offset: 10 }}
                            />
                            <Tooltip
                                contentStyle={{
                                    backgroundColor: 'rgba(255, 255, 255, 0.9)',
                                    borderRadius: '8px',
                                    border: '1px solid #e2e8f0',
                                    boxShadow: '0 4px 6px -1px rgba(0, 0, 0, 0.1)',
                                }}
                                labelStyle={{ color: '#64748b' }}
                            />
                            <Area
                                yAxisId="left"
                                type="monotone"
                                dataKey="total_requests"
                                name="Requests"
                                stroke="#3b82f6"
                                fillOpacity={1}
                                fill="url(#colorRequests)"
                            />
                            <Line
                                yAxisId="right"
                                type="monotone"
                                dataKey="avg_latency_ms"
                                name="Avg Latency"
                                stroke="#f59e0b"
                                strokeWidth={2}
                                dot={false}
                            />
                        </ComposedChart>
                    </ResponsiveContainer>
                </div>
            </CardContent>
        </Card>
    );
}
