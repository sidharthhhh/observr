/**
 * Main App Component with Routing and Layout
 */

import React, { useEffect } from 'react';
import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Toaster } from 'react-hot-toast';
import { useUIStore } from '@/stores/uiStore';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { Layout } from '@/components/Layout';
import { OverviewView } from '@/views/Overview';
import { ServicesView } from '@/views/Services';
import { RoutesView } from '@/views/RoutesView';
import { SlowAPIsView } from '@/views/SlowAPIsView';
import { ActiveServicesView } from '@/views/ActiveServices/ActiveServicesView';
import { AlertsView } from '@/views/Alerts/AlertsView';

// Create React Query client
const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            refetchOnWindowFocus: false,
            retry: 1,
            staleTime: 10000,
        },
    },
});

function App() {
    const { isDarkMode, autoRefresh, refreshInterval } = useUIStore();
    const { refreshTimeRange } = useTimeRangeStore();

    // Initialize dark mode on mount
    useEffect(() => {
        if (isDarkMode) {
            document.documentElement.classList.add('dark');
        }
    }, []);

    // Auto-refresh time range
    useEffect(() => {
        if (!autoRefresh) return;

        const interval = setInterval(() => {
            refreshTimeRange();
        }, refreshInterval * 1000);

        return () => clearInterval(interval);
    }, [autoRefresh, refreshInterval, refreshTimeRange]);

    return (
        <QueryClientProvider client={queryClient}>
            <BrowserRouter>
                <Layout>
                    <Routes>
                        <Route path="/" element={<Navigate to="/overview" replace />} />
                        <Route path="/overview" element={<OverviewView />} />
                        <Route path="/services" element={<ServicesView />} />
                        <Route path="/active-services" element={<ActiveServicesView />} />
                        <Route path="/routes" element={<RoutesView />} />
                        <Route path="/slow-apis" element={<SlowAPIsView />} />
                        <Route path="/alerts" element={<AlertsView />} />
                    </Routes>
                </Layout>
            </BrowserRouter>

            <Toaster
                position="top-right"
                toastOptions={{
                    duration: 4000,
                    style: {
                        background: isDarkMode ? '#1f2937' : '#fff',
                        color: isDarkMode ? '#f3f4f6' : '#111827',
                    },
                }}
            />
        </QueryClientProvider>
    );
}

export default App;
