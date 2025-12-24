import React, { useState } from 'react';
import { OrganizationTab } from './OrganizationTab';
import { ProfileTab } from './ProfileTab';
import { UsersTab } from './UsersTab';
import { useAuthStore } from '../../stores/authStore';
import { ErrorBoundary } from '../../components/ErrorBoundary';

export const Settings: React.FC = () => {
    const { user, hasPermission } = useAuthStore();
    const [activeTab, setActiveTab] = useState<'organization' | 'profile' | 'users'>('profile');
    const canManageUsers = hasPermission('manage_users');

    return (
        <ErrorBoundary>
            <div className="settings-container">
                <div className="settings-header">
                    <h1>Settings</h1>
                    <p>View your organization information and manage your profile</p>
                </div>

                <div className="settings-tabs">
                    {(user?.is_platform_admin || canManageUsers) && (
                        <button
                            className={`tab-button ${activeTab === 'organization' ? 'active' : ''}`}
                            onClick={() => setActiveTab('organization')}
                        >
                            Organization
                        </button>
                    )}

                    {canManageUsers && (
                        <button
                            className={`tab-button ${activeTab === 'users' ? 'active' : ''}`}
                            onClick={() => setActiveTab('users')}
                        >
                            Users
                        </button>
                    )}

                    <button
                        className={`tab-button ${activeTab === 'profile' ? 'active' : ''}`}
                        onClick={() => setActiveTab('profile')}
                    >
                        Profile
                    </button>
                </div>

                <div className="settings-content">
                    {activeTab === 'organization' && (user?.is_platform_admin || canManageUsers) && <OrganizationTab />}
                    {activeTab === 'users' && canManageUsers && <UsersTab />}
                    {activeTab === 'profile' && <ProfileTab />}
                </div>

                <style>{`
                    .settings-container {
                        max-width: 1000px;
                        margin: 0 auto;
                        padding: 40px 20px;
                    }

                    .settings-header {
                        margin-bottom: 32px;
                    }

                    .settings-header h1 {
                        margin: 0 0 8px 0;
                        font-size: 32px;
                        font-weight: 700;
                        color: #fff;
                    }

                    .settings-header p {
                        margin: 0;
                        color: #9ca3af;
                        font-size: 15px;
                    }

                    .settings-tabs {
                        display: flex;
                        gap: 8px;
                        border-bottom: 2px solid #2a2a3e;
                        margin-bottom: 32px;
                    }

                    .tab-button {
                        padding: 12px 24px;
                        background: none;
                        border: none;
                        color: #9ca3af;
                        font-weight: 500;
                        cursor: pointer;
                        border-bottom: 3px solid transparent;
                        margin-bottom: -2px;
                        transition: all 0.2s;
                    }

                    .tab-button:hover {
                        color: #fff;
                    }

                    .tab-button.active {
                        color: #667eea;
                        border-bottom-color: #667eea;
                    }

                    .settings-content {
                        background: #1a1a2e;
                        border: 1px solid #2a2a3e;
                        border-radius: 16px;
                        padding: 32px;
                    }
                `}</style>
            </div>
        </ErrorBoundary>
    );
};

export default Settings;
