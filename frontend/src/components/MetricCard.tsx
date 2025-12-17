/**
 * MetricCard - Reusable component for displaying single metrics
 * Separate module for consistency and easy updates
 */

import React from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/Card';
import { Skeleton } from '@/components/ui/Skeleton';
import { TrendingUp, TrendingDown, Minus } from 'lucide-react';

interface MetricCardProps {
    title: string;
    value: string | number;
    subtitle?: string;
    trend?: 'up' | 'down' | 'neutral';
    trendValue?: string;
    loading?: boolean;
    Icon?: React.ComponentType<{ className?: string }>;
}

export function MetricCard({
    title,
    value,
    subtitle,
    trend,
    trendValue,
    loading,
    Icon,
}: MetricCardProps) {
    if (loading) {
        return (
            <Card>
                <CardHeader className="pb-2">
                    <Skeleton className="h-4 w-24" />
                </CardHeader>
                <CardContent>
                    <Skeleton className="h-8 w-32 mb-2" />
                    <Skeleton className="h-3 w-16" />
                </CardContent>
            </Card>
        );
    }

    const TrendIcon = trend === 'up' ? TrendingUp : trend === 'down' ? TrendingDown : Minus;
    const trendColor =
        trend === 'up'
            ? 'text-green-600 dark:text-green-400'
            : trend === 'down'
                ? 'text-red-600 dark:text-red-400'
                : 'text-gray-600 dark:text-gray-400';

    return (
        <Card>
            <CardHeader className="flex flex-row items-center justify-between space-y-0 pb-2">
                <CardTitle className="text-sm font-medium text-muted-foreground">
                    {title}
                </CardTitle>
                {Icon && <Icon className="h-4 w-4 text-muted-foreground" />}
            </CardHeader>
            <CardContent>
                <div className="text-2xl font-bold">{value}</div>
                {(subtitle || trendValue) && (
                    <div className="flex items-center gap-2 mt-1">
                        {trend && trendValue && (
                            <div className={`flex items-center text-xs ${trendColor}`}>
                                <TrendIcon className="h-3 w-3 mr-1" />
                                <span>{trendValue}</span>
                            </div>
                        )}
                        {subtitle && (
                            <p className="text-xs text-muted-foreground">{subtitle}</p>
                        )}
                    </div>
                )}
            </CardContent>
        </Card>
    );
}
