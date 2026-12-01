import React, { useState } from 'react';
import { OrganizationTab } from './OrganizationTab';
import { ProfileTab } from './ProfileTab';
import { UsersTab } from './UsersTab';
import { RolesTab } from './RolesTab';
import { useAuthStore } from '../../stores/authStore';
import { ErrorBoundary } from '../../components/ErrorBoundary';

export const Settings: React.FC = () => {
    const { user, hasPermission } = useAuthStore();
    const [activeTab, setActiveTab] = useState<'organization' | 'profile' | 'users' | 'roles'>('profile');
    const canManageUsers = hasPermission('manage_users');

    return (
        <ErrorBoundary>
            <div className="max-w-5xl mx-auto py-10 px-5">
                <div className="mb-8">
                    <h1 className="text-3xl font-bold text-gray-900 dark:text-white mb-2">Settings</h1>
                    <p className="text-gray-500 dark:text-gray-400 text-sm">
                        View your organization information and manage your profile
                    </p>
                </div>

                <div className="flex gap-2 border-b-2 border-gray-200 dark:border-[#2a2a3e] mb-8">
                    {(user?.is_platform_admin || canManageUsers) && (
                        <button
                            className={`px-6 py-3 bg-transparent border-0 font-medium text-sm cursor-pointer border-b-[3px] -mb-[2px] transition-all duration-200 
                            ${activeTab === 'organization'
                                    ? 'text-primary border-primary'
                                    : 'text-gray-500 dark:text-gray-400 border-transparent hover:text-gray-900 dark:hover:text-white'
                                }`}
                            onClick={() => setActiveTab('organization')}
                        >
                            Organization
                        </button>
                    )}

                    {canManageUsers && (
                        <button
                            className={`px-6 py-3 bg-transparent border-0 font-medium text-sm cursor-pointer border-b-[3px] -mb-[2px] transition-all duration-200 
                            ${activeTab === 'users'
                                    ? 'text-primary border-primary'
                                    : 'text-gray-500 dark:text-gray-400 border-transparent hover:text-gray-900 dark:hover:text-white'
                                }`}
                            onClick={() => setActiveTab('users')}
                        >
                            Users
                        </button>
                    )}

                    {canManageUsers && (
                        <button
                            className={`px-6 py-3 bg-transparent border-0 font-medium text-sm cursor-pointer border-b-[3px] -mb-[2px] transition-all duration-200 
                            ${activeTab === 'roles'
                                    ? 'text-primary border-primary'
                                    : 'text-gray-500 dark:text-gray-400 border-transparent hover:text-gray-900 dark:hover:text-white'
                                }`}
                            onClick={() => setActiveTab('roles')}
                        >
                            Roles
                        </button>
                    )}

                    <button
                        className={`px-6 py-3 bg-transparent border-0 font-medium text-sm cursor-pointer border-b-[3px] -mb-[2px] transition-all duration-200 
                        ${activeTab === 'profile'
                                ? 'text-primary border-primary'
                                : 'text-gray-500 dark:text-gray-400 border-transparent hover:text-gray-900 dark:hover:text-white'
                            }`}
                        onClick={() => setActiveTab('profile')}
                    >
                        Profile
                    </button>
                </div>

                <div className="bg-white dark:bg-[#1a1a2e] border border-gray-200 dark:border-[#2a2a3e] rounded-xl p-8 shadow-sm dark:shadow-none">
                    {activeTab === 'organization' && (user?.is_platform_admin || canManageUsers) && <OrganizationTab />}
                    {activeTab === 'users' && canManageUsers && <UsersTab />}
                    {activeTab === 'roles' && canManageUsers && <RolesTab />}
                    {activeTab === 'profile' && <ProfileTab />}
                </div>
            </div>
        </ErrorBoundary>
    );
};

export default Settings;
