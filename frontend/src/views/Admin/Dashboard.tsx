import React, { useEffect, useState } from 'react';
import { useAdminStore } from '../../stores/adminStore';
import { toast } from 'react-hot-toast';

export const Dashboard: React.FC = () => {
    const { organizations, users, fetchOrganizations, fetchAllUsers } = useAdminStore();
    const [stats, setStats] = useState({
        totalOrgs: 0,
        activeOrgs: 0,
        premiumOrgs: 0,
        totalUsers: 0,
    });

    useEffect(() => {
        fetchOrganizations();
        fetchAllUsers();
    }, []);

    useEffect(() => {
        setStats({
            totalOrgs: organizations.length,
            activeOrgs: organizations.filter(o => o.status === 'active').length,
            premiumOrgs: organizations.filter(o => o.tier === 'premium').length,
            totalUsers: users.length,
        });
    }, [organizations, users]);

    return (
        <div className="dashboard">
            <h1>Dashboard Overview</h1>

            {/* Stats Cards */}
            <div className="stats-grid">
                <div className="stat-card">
                    <div className="stat-icon">🏢</div>
                    <div className="stat-content">
                        <div className="stat-value">{stats.totalOrgs}</div>
                        <div className="stat-label">Total Organizations</div>
                    </div>
                </div>

                <div className="stat-card">
                    <div className="stat-icon">✅</div>
                    <div className="stat-content">
                        <div className="stat-value">{stats.activeOrgs}</div>
                        <div className="stat-label">Active Orgs</div>
                    </div>
                </div>

                <div className="stat-card">
                    <div className="stat-icon">✨</div>
                    <div className="stat-content">
                        <div className="stat-value">{stats.premiumOrgs}</div>
                        <div className="stat-label">Premium Orgs</div>
                    </div>
                </div>

                <div className="stat-card">
                    <div className="stat-icon">👥</div>
                    <div className="stat-content">
                        <div className="stat-value">{stats.totalUsers}</div>
                        <div className="stat-label">Total Users</div>
                    </div>
                </div>
            </div>

            {/* Recent Organizations */}
            <div className="section">
                <h2>Recent Organizations</h2>
                <div className="org-list">
                    {organizations.slice(0, 5).map(org => (
                        <div key={org.id} className="org-item">
                            <div className="org-info">
                                <div className="org-name">{org.name}</div>
                                <div className="org-meta">
                                    <span className={`tier-badge ${org.tier}`}>
                                        {org.tier === 'premium' ? '✨ Premium' : '🚀 Basic'}
                                    </span>
                                    <span>{org.user_count} users</span>
                                </div>
                            </div>
                            <div className={`status-badge ${org.status}`}>
                                {org.status}
                            </div>
                        </div>
                    ))}
                </div>
            </div>

            <style>{`
                .dashboard h1 {
                    margin: 0 0 32px 0;
                    font-size: 32px;
                    font-weight: 700;
                }

                .stats-grid {
                    display: grid;
                    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
                    gap: 24px;
                    margin-bottom: 40px;
                }

                .stat-card {
                    background: linear-gradient(135deg, #1a1a2e 0%, #16213e 100%);
                    border: 1px solid #2a2a3e;
                    border-radius: 16px;
                    padding: 24px;
                    display: flex;
                    align-items: center;
                    gap: 20px;
                    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.3);
                }

                .stat-icon {
                    font-size: 48px;
                    line-height: 1;
                }

                .stat-content {
                    flex: 1;
                }

                .stat-value {
                    font-size: 36px;
                    font-weight: 700;
                    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                    -webkit-background-clip: text;
                    -webkit-text-fill-color: transparent;
                }

                .stat-label {
                    color: #9ca3af;
                    font-size: 14px;
                    margin-top: 4px;
                }

                .section {
                    background: #1a1a2e;
                    border: 1px solid #2a2a3e;
                    border-radius: 16px;
                    padding: 32px;
                }

                .section h2 {
                    margin: 0 0 24px 0;
                    font-size: 20px;
                    font-weight: 600;
                }

                .org-list {
                    display: flex;
                    flex-direction: column;
                    gap: 16px;
                }

                .org-item {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    padding: 16px;
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 12px;
                    transition: all 0.2s;
                }

                .org-item:hover {
                    border-color: #667eea;
                    transform: translateY(-2px);
                }

                .org-info {
                    flex: 1;
                }

                .org-name {
                    font-size: 16px;
                    font-weight: 600;
                    margin-bottom: 8px;
                }

                .org-meta {
                    display: flex;
                    gap: 12px;
                    align-items: center;
                    font-size: 14px;
                    color: #9ca3af;
                }

                .tier-badge {
                    padding: 4px 12px;
                    border-radius: 12px;
                    font-size: 12px;
                    font-weight: 600;
                }

                .tier-badge.premium {
                    background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
                    color: white;
                }

                .tier-badge.basic {
                    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
                    color: white;
                }

                .status-badge {
                    padding: 6px 16px;
                    border-radius: 20px;
                    font-size: 13px;
                    font-weight: 600;
                    text-transform: capitalize;
                }

                .status-badge.active {
                    background: rgba(16, 185, 129, 0.2);
                    color: #10b981;
                }

                .status-badge.suspended {
                    background: rgba(245, 158, 11, 0.2);
                    color: #f59e0b;
                }
            `}</style>
        </div>
    );
};
