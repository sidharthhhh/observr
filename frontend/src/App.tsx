import React, { useEffect } from 'react';
import { BrowserRouter, Routes, Route, Navigate, useLocation } from 'react-router-dom';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { Toaster } from 'react-hot-toast';
import { useUIStore } from '@/stores/uiStore';
import { useAuthStore } from '@/stores/authStore';
import { useTimeRangeStore } from '@/stores/timeRangeStore';
import { Layout } from '@/components/Layout';
import { OverviewView } from '@/views/Overview';
import { ServicesView } from '@/views/Services';
import { RoutesView } from '@/views/RoutesView';
import { SlowAPIsView } from '@/views/SlowAPIsView';
import { ActiveServicesView } from '@/views/ActiveServices/ActiveServicesView';
import { AlertsView } from '@/views/Alerts/AlertsView';
import { LoginPage, RegisterPage } from '@/views/Auth';
import Settings from '@/views/Settings';
import { AdminLayout } from '@/views/Admin';
import { Dashboard } from '@/views/Admin/Dashboard';
import { Organizations } from '@/views/Admin/Organizations';
import { Users } from '@/views/Admin/Users';
import { AdminSettings } from '@/views/Admin/Settings';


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

// Protected Route wrapper
const ProtectedRoute = ({ children }: { children: React.ReactNode }) => {
    const user = useAuthStore((state) => state.user);
    const location = useLocation();

    if (!user) {
        return <Navigate to="/login" state={{ from: location }} replace />;
    }

    return <>{children}</>;
};

// Admin Route wrapper
const AdminRoute = ({ children }: { children: React.ReactNode }) => {
    const user = useAuthStore((state) => state.user);

    if (!user?.is_platform_admin) {
        return <Navigate to="/settings" replace />;
    }

    return <>{children}</>;
};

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
                <Routes>
                    {/* Public Routes */}
                    <Route path="/login" element={<LoginPage />} />
                    <Route path="/register" element={<RegisterPage />} />

                    {/* Admin Routes */}
                    <Route path="/admin/*" element={
                        <ProtectedRoute>
                            <AdminRoute>
                                <AdminLayout>
                                    <Routes>
                                        <Route path="/dashboard" element={<Dashboard />} />
                                        <Route path="/organizations" element={<Organizations />} />
                                        <Route path="/users" element={<Users />} />
                                        <Route path="/settings" element={<AdminSettings />} />
                                    </Routes>
                                </AdminLayout>
                            </AdminRoute>
                        </ProtectedRoute>
                    } />

                    {/* Protected Routes */}
                    <Route path="/*" element={
                        <ProtectedRoute>
                            <Layout>
                                <Routes>
                                    <Route path="/" element={<Navigate to="/overview" replace />} />
                                    <Route path="/overview" element={<OverviewView />} />
                                    <Route path="/services" element={<ServicesView />} />
                                    <Route path="/active-services" element={<ActiveServicesView />} />
                                    <Route path="/routes" element={<RoutesView />} />
                                    <Route path="/slow-apis" element={<SlowAPIsView />} />
                                    <Route path="/alerts" element={<AlertsView />} />
                                    <Route path="/settings" element={<Settings />} />
                                </Routes>
                            </Layout>
                        </ProtectedRoute>
                    } />
                </Routes>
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
