/**
 * Layout Component - Main layout with sidebar and header
 */

import React from 'react';
import { NavLink, useNavigate } from 'react-router-dom';
import { useUIStore } from '@/stores/uiStore';
import { useAuthStore } from '@/stores/authStore';
import { TimeRangePicker } from '@/components/TimeRangePicker';
import {
    Activity,
    Server,
    Route,
    AlertTriangle,
    Moon,
    Sun,
    Menu,
    Zap,
    Bell,
    LogOut,
    Building,
    Settings,
} from 'lucide-react';
import { Button } from '@/components/ui/Button';

interface LayoutProps {
    children: React.ReactNode;
}

const navigation = [
    { name: 'Overview', href: '/overview', icon: Activity },
    { name: 'Services', href: '/services', icon: Server },
    { name: 'Active Services', href: '/active-services', icon: Zap },
    { name: 'Routes', href: '/routes', icon: Route },
    { name: 'Slow APIs', href: '/slow-apis', icon: AlertTriangle },
    { name: 'Alerts', href: '/alerts', icon: Bell },
    { name: 'Settings', href: '/settings', icon: Settings },
];

export function Layout({ children }: LayoutProps) {
    const { isDarkMode, toggleDarkMode, isSidebarCollapsed, toggleSidebar } =
        useUIStore();
    const { user, logout } = useAuthStore();
    const navigate = useNavigate();

    const handleLogout = () => {
        logout();
        navigate('/login');
    };

    return (
        <div className="min-h-screen bg-background">
            {/* Sidebar */}
            <aside
                className={`fixed inset-y-0 left-0 z-50 bg-card border-r transition-all duration-300 ${isSidebarCollapsed ? 'w-16' : 'w-64'
                    }`}
            >
                <div className="flex h-full flex-col">
                    {/* Logo */}
                    <div className="flex h-16 items-center border-b px-4">
                        {!isSidebarCollapsed ? (
                            <div className="flex items-center gap-2">
                                <Activity className="h-6 w-6 text-primary" />
                                <span className="font-bold text-lg">Observer</span>
                            </div>
                        ) : (
                            <Activity className="h-6 w-6 text-primary mx-auto" />
                        )}
                    </div>

                    {/* Navigation */}
                    <nav className="flex-1 space-y-1 px-2 py-4">
                        {navigation.map((item) => (
                            <NavLink
                                key={item.name}
                                to={item.href}
                                className={({ isActive }) =>
                                    `flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${isActive
                                        ? 'bg-primary text-primary-foreground'
                                        : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
                                    }`
                                }
                            >
                                <item.icon className="h-5 w-5 flex-shrink-0" />
                                {!isSidebarCollapsed && <span>{item.name}</span>}
                            </NavLink>
                        ))}
                        {user?.is_platform_admin && (
                            <NavLink
                                to="/admin/dashboard"
                                className={({ isActive }) =>
                                    `flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors ${isActive
                                        ? 'bg-primary text-primary-foreground'
                                        : 'text-muted-foreground hover:bg-accent hover:text-accent-foreground'
                                    }`
                                }
                            >
                                <Building className="h-5 w-5 flex-shrink-0" />
                                {!isSidebarCollapsed && <span>Platform Admin</span>}
                            </NavLink>
                        )}
                    </nav>

                    {/* Footer */}
                    <div className="border-t p-4 space-y-2">
                        {!isSidebarCollapsed && user && (
                            <div className="px-3 py-2 text-xs text-muted-foreground truncate">
                                <div className="font-medium text-foreground truncate">{user.full_name || user.email}</div>
                                <div className="truncate">{user.email}</div>
                            </div>
                        )}
                        <Button
                            variant="ghost"
                            size="sm"
                            onClick={toggleDarkMode}
                            className="w-full justify-start"
                        >
                            {isDarkMode ? (
                                <Sun className="h-4 w-4" />
                            ) : (
                                <Moon className="h-4 w-4" />
                            )}
                            {!isSidebarCollapsed && (
                                <span className="ml-2">
                                    {isDarkMode ? 'Light' : 'Dark'} Mode
                                </span>
                            )}
                        </Button>
                        <Button
                            variant="ghost"
                            size="sm"
                            onClick={handleLogout}
                            className="w-full justify-start text-destructive hover:text-destructive"
                        >
                            <LogOut className="h-4 w-4" />
                            {!isSidebarCollapsed && <span className="ml-2">Logout</span>}
                        </Button>
                    </div>
                </div>
            </aside>

            {/* Main Content */}
            <div
                className={`transition-all duration-300 ${isSidebarCollapsed ? 'ml-16' : 'ml-64'
                    }`}
            >
                {/* Header */}
                <header className="sticky top-0 z-40 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
                    <div className="flex h-16 items-center justify-between px-6">
                        <Button
                            variant="ghost"
                            size="icon"
                            onClick={toggleSidebar}
                        >
                            <Menu className="h-5 w-5" />
                        </Button>

                        <TimeRangePicker />
                    </div>
                </header>

                {/* Page Content */}
                <main className="p-6">{children}</main>
            </div>
        </div>
    );
}
