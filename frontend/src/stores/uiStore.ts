/**
 * UI Store - Global UI state (dark mode, refresh interval, etc.)
 */

import { create } from 'zustand';
import { devtools, persist } from 'zustand/middleware';

export interface UIState {
    // Dark mode
    isDarkMode: boolean;
    toggleDarkMode: () => void;

    // Auto-refresh
    autoRefresh: boolean;
    refreshInterval: number; // in seconds
    setAutoRefresh: (enabled: boolean) => void;
    setRefreshInterval: (interval: number) => void;

    // Sidebar
    isSidebarCollapsed: boolean;
    toggleSidebar: () => void;
}

export const useUIStore = create<UIState>()(
    devtools(
        persist(
            (set) => ({
                // Defaults
                isDarkMode: false,
                autoRefresh: true,
                refreshInterval: 30,
                isSidebarCollapsed: false,

                // Actions
                toggleDarkMode: () =>
                    set(
                        (state) => {
                            const newMode = !state.isDarkMode;
                            // Toggle dark class on document
                            document.documentElement.classList.toggle('dark', newMode);
                            return { isDarkMode: newMode };
                        },
                        false,
                        'toggleDarkMode'
                    ),

                setAutoRefresh: (enabled) =>
                    set({ autoRefresh: enabled }, false, 'setAutoRefresh'),

                setRefreshInterval: (interval) =>
                    set({ refreshInterval: interval }, false, 'setRefreshInterval'),

                toggleSidebar: () =>
                    set(
                        (state) => ({ isSidebarCollapsed: !state.isSidebarCollapsed }),
                        false,
                        'toggleSidebar'
                    ),
            }),
            {
                name: 'observer-ui-storage',
            }
        ),
        { name: 'UIStore' }
    )
);
