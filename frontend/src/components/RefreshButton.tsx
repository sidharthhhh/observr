/**
 * RefreshButton - Component for manual and auto-refresh
 */

import React from 'react';
import { Button } from '@/components/ui/Button';
import { useUIStore } from '@/stores/uiStore';
import { RefreshCw } from 'lucide-react';

interface RefreshButtonProps {
    onRefresh: () => void;
    loading?: boolean;
}

export function RefreshButton({ onRefresh, loading }: RefreshButtonProps) {
    const { autoRefresh, setAutoRefresh } = useUIStore();

    return (
        <div className="flex items-center gap-2">
            <Button
                variant="outline"
                size="sm"
                onClick={onRefresh}
                disabled={loading}
            >
                <RefreshCw className={`h-4 w-4 mr-2 ${loading ? 'animate-spin' : ''}`} />
                Refresh
            </Button>

            <Button
                variant={autoRefresh ? 'default' : 'outline'}
                size="sm"
                onClick={() => setAutoRefresh(!autoRefresh)}
            >
                Auto-Refresh: {autoRefresh ? 'ON' : 'OFF'}
            </Button>
        </div>
    );
}
