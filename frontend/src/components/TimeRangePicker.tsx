/**
 * TimeRangePicker - Component for selecting time ranges
 */

import React from 'react';
import { Button } from '@/components/ui/Button';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { Clock } from 'lucide-react';

const presets = [
    { label: 'Last Hour', value: '1h' as const },
    { label: 'Last 6 Hours', value: '6h' as const },
    { label: 'Last 24 Hours', value: '24h' as const },
    { label: 'Last 7 Days', value: '7d' as const },
];

export function TimeRangePicker() {
    const { preset, setPreset } = useTimeRangeStore();

    return (
        <div className="flex items-center gap-2">
            <Clock className="h-4 w-4 text-muted-foreground" />
            <div className="flex gap-1">
                {presets.map(({ label, value }) => (
                    <Button
                        key={value}
                        variant={preset === value ? 'default' : 'outline'}
                        size="sm"
                        onClick={() => setPreset(value)}
                    >
                        {label}
                    </Button>
                ))}
            </div>
        </div>
    );
}
