/**
 * Time Range Store - Zustand store for global time range state
 * Separate module for easy state debugging
 */

import { create } from 'zustand';
import { devtools } from 'zustand/middleware';

export interface TimeRangeState {
    // Time range in Unix seconds
    start: number;
    end: number;

    // Preset options
    preset: '1h' | '6h' | '24h' | '7d' | 'custom';

    // Actions
    setTimeRange: (start: number, end: number) => void;
    setPreset: (preset: '1h' | '6h' | '24h' | '7d') => void;
    refreshTimeRange: () => void;
}

/**
 * Calculate time range based on preset
 */
function getTimeRangeForPreset(preset: string): { start: number; end: number } {
    const now = Math.floor(Date.now() / 1000);

    switch (preset) {
        case '1h':
            return { start: now - 3600, end: now };
        case '6h':
            return { start: now - 6 * 3600, end: now };
        case '24h':
            return { start: now - 24 * 3600, end: now };
        case '7d':
            return { start: now - 7 * 24 * 3600, end: now };
        default:
            return { start: now - 3600, end: now };
    }
}

export const useTimeRangeStore = create<TimeRangeState>()(
    devtools(
        (set, get) => {
            const initial = getTimeRangeForPreset('1h');

            return {
                start: initial.start,
                end: initial.end,
                preset: '1h',

                setTimeRange: (start, end) =>
                    set({ start, end, preset: 'custom' }, false, 'setTimeRange'),

                setPreset: (preset) => {
                    const range = getTimeRangeForPreset(preset);
                    set(
                        { ...range, preset },
                        false,
                        `setPreset:${preset}`
                    );
                },

                refreshTimeRange: () => {
                    const { preset } = get();
                    if (preset !== 'custom') {
                        const range = getTimeRangeForPreset(preset);
                        set(range, false, 'refreshTimeRange');
                    }
                },
            };
        },
        { name: 'TimeRangeStore' }
    )
);
