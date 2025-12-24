import React from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useAuthStore } from '../../stores/authStore';

interface AdminLayoutProps {
    children: React.ReactNode;
}

export const AdminLayout: React.FC<AdminLayoutProps> = ({ children }) => {
    const location = useLocation();
    const navigate = useNavigate();
    const { user, logout } = useAuthStore();

    const handleLogout = () => {
        logout();
        navigate('/login');
    };

    const isActive = (path: string) => location.pathname.startsWith(path);

    return (
        <div className="admin-layout">
            {/* Header */}
            <header className="admin-header">
                <div className="header-content">
                    <div className="header-left">
                        <h1>🎛️ Admin Dashboard</h1>
                        <span className="platform-badge">Platform Admin</span>
                    </div>
                    <div className="header-right">
                        <div className="user-menu">
                            <span>{user?.full_name}</span>
                            <button onClick={handleLogout} className="logout-btn">Logout</button>
                        </div>
                    </div>
                </div>
            </header>

            {/* Navigation */}
            <nav className="admin-nav">
                <Link
                    to="/admin/dashboard"
                    className={`nav-link ${isActive('/admin/dashboard') ? 'active' : ''}`}
                >
                    📊 Dashboard
                </Link>
                <Link
                    to="/admin/organizations"
                    className={`nav-link ${isActive('/admin/organizations') ? 'active' : ''}`}
                >
                    🏢 Organizations
                </Link>
                <Link
                    to="/admin/users"
                    className={`nav-link ${isActive('/admin/users') ? 'active' : ''}`}
                >
                    👥 Users
                </Link>
                <Link
                    to="/admin/settings"
                    className={`nav-link ${isActive('/admin/settings') ? 'active' : ''}`}
                >
                    ⚙️ Settings
                </Link>
            </nav>

            {/* Main Content */}
            <main className="admin-main">
                {children}
            </main>

            <style>{`
                .admin-layout {
                    min-height: 100vh;
                    background: #0a0a0f;
                    color: #fff;
                }

                .admin-header {
                    background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
                    border-bottom: 1px solid #2a2a3e;
                    padding: 0 40px;
                    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.3);
                }

                .header-content {
                    max-width: 1600px;
                    margin: 0 auto;
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    padding: 20px 0;
                }

                .header-left {
                    display: flex;
                    align-items: center;
                    gap: 16px;
                }

                .header-left h1 {
                    margin: 0;
                    font-size: 24px;
                    font-weight: 700;
                    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                    -webkit-background-clip: text;
                    -webkit-text-fill-color: transparent;
                }

                .platform-badge {
                    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
                    color: white;
                    padding: 4px 12px;
                    border-radius: 12px;
                    font-size: 12px;
                    font-weight: 600;
                }

                .user-menu {
                    display: flex;
                    align-items: center;
                    gap: 16px;
                }

                .user-menu span {
                    color: #e5e7eb;
                }

                .logout-btn {
                    background: #374151;
                    color: white;
                    border: none;
                    padding: 8px 16px;
                    border-radius: 6px;
                    cursor: pointer;
                    font-weight: 500;
                    transition: all 0.2s;
                }

                .logout-btn:hover {
                    background: #4b5563;
                }

                .admin-nav {
                    background: #1a1a2e;
                    border-bottom: 1px solid #2a2a3e;
                    padding: 0 40px;
                    display: flex;
                    gap: 8px;
                }

                .nav-link {
                    padding: 16px 24px;
                    color: #9ca3af;
                    text-decoration: none;
                    font-weight: 500;
                    border-bottom: 3px solid transparent;
                    transition: all 0.2s;
                }

                .nav-link:hover {
                    color: #fff;
                    background: rgba(255, 255, 255, 0.05);
                }

                .nav-link.active {
                    color: #667eea;
                    border-bottom-color: #667eea;
                    background: rgba(102, 126, 234, 0.1);
                }

                .admin-main {
                    max-width: 1600px;
                    margin: 0 auto;
                    padding: 40px;
                }

                @media (max-width: 768px) {
                    .admin-header {
                        padding: 0 20px;
                    }

                    .header-content {
                        flex-direction: column;
                        gap: 16px;
                        align-items: flex-start;
                    }

                    .admin-nav {
                        padding: 0 20px;
                        overflow-x: auto;
                    }

                    .admin-main {
                        padding: 20px;
                    }
                }
            `}</style>
        </div>
    );
};
