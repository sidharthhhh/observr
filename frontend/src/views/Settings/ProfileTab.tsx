import React, { useState } from 'react';
import { useAuthStore } from '../../stores/authStore';
import toast from 'react-hot-toast';

export const ProfileTab: React.FC = () => {
    const { user, organization, fetchProfile } = useAuthStore();
    const [loading, setLoading] = useState(false);

    React.useEffect(() => {
        fetchProfile();
    }, [fetchProfile]);

    const handleChangePassword = async (e: React.FormEvent<HTMLFormElement>) => {
        // ... (existing password logic)
        e.preventDefault();
        const formData = new FormData(e.currentTarget);
        const currentPassword = formData.get('currentPassword') as string;
        const newPassword = formData.get('newPassword') as string;
        const confirmPassword = formData.get('confirmPassword') as string;

        if (newPassword !== confirmPassword) {
            toast.error('New passwords do not match');
            return;
        }

        if (newPassword.length < 6) {
            toast.error('Password must be at least 6 characters long');
            return;
        }

        setLoading(true);
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch('/api/v1/profile/password', {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({
                    current_password: currentPassword,
                    new_password: newPassword
                })
            });

            if (!response.ok) {
                const text = await response.text();
                let message = text || 'Failed to update password';
                try {
                    const parsed = JSON.parse(text);
                    message = parsed.error || parsed.message || message;
                } catch {
                    // backend http.Error returns plain text
                }
                throw new Error(message);
            }

            toast.success('Password updated successfully');
            e.currentTarget.reset();
        } catch (error) {
            toast.error((error as Error).message);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="max-w-4xl py-5">
            <div className="bg-white dark:bg-[#1a1a2e] border border-gray-200 dark:border-transparent rounded-lg p-8 mb-8 shadow-sm dark:shadow-none">
                <div className="flex justify-between items-center border-b border-gray-200 dark:border-[#2a2a3e] pb-4 mb-6">
                    <h2 className="m-0 text-xl font-semibold text-gray-900 dark:text-white">My Profile</h2>
                    {organization?.logo_url && (
                        <div className="h-10">
                            <img src={organization.logo_url} alt={organization.name || 'Organization Logo'} className="h-full w-auto object-contain" />
                        </div>
                    )}
                </div>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-8">
                    <div>
                        <label className="block text-gray-500 dark:text-[#9ca3af] text-sm mb-2">Full Name</label>
                        <div className="text-gray-900 dark:text-white text-base font-medium">{user?.full_name || '-'}</div>
                    </div>
                    <div>
                        <label className="block text-gray-500 dark:text-[#9ca3af] text-sm mb-2">Email Address</label>
                        <div className="text-gray-900 dark:text-white text-base font-medium">{user?.email || '-'}</div>
                    </div>
                    <div>
                        <label className="block text-gray-500 dark:text-[#9ca3af] text-sm mb-2">Organization</label>
                        <div className="text-gray-900 dark:text-white text-base font-medium">{organization?.name || '-'}</div>
                    </div>
                    <div>
                        <label className="block text-gray-500 dark:text-[#9ca3af] text-sm mb-2">Roles</label>
                        <div className="flex gap-2 flex-wrap">
                            {user?.roles && user.roles.length > 0 ? (
                                user.roles.map(role => (
                                    <span
                                        key={role.id}
                                        className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-medium text-white
                                        ${role.is_system ? 'bg-indigo-500' : 'bg-emerald-500'}`}
                                    >
                                        {role.is_system && <span className="text-[10px]">🔒</span>}
                                        {role.name}
                                    </span>
                                ))
                            ) : (
                                <span className="text-gray-400 italic">No roles assigned</span>
                            )}
                        </div>
                    </div>

                    <div className="col-span-full">
                        <label className="block text-gray-500 dark:text-[#9ca3af] text-sm mb-2">Permissions</label>
                        <div className="flex flex-col gap-5">
                            {user?.roles && user.roles.length > 0 ? (
                                (() => {
                                    // Aggregate all permissions from all roles
                                    const allPermissions = new Map();
                                    user.roles.forEach(role => {
                                        role.permissions?.forEach(perm => {
                                            allPermissions.set(perm.name, perm);
                                        });
                                    });

                                    const permArray = Array.from(allPermissions.values());

                                    if (permArray.length === 0) {
                                        return <span className="text-gray-400 italic">No permissions granted</span>;
                                    }

                                    // Group by category
                                    const monitoring = permArray.filter(p => p.name.includes('view_'));
                                    const management = permArray.filter(p => p.name.includes('manage_'));

                                    return (
                                        <>
                                            {monitoring.length > 0 && (
                                                <div>
                                                    <h4 className="m-0 mb-3 text-gray-700 dark:text-[#e5e7eb] text-sm font-semibold">👁️ Monitoring</h4>
                                                    <div className="flex flex-wrap gap-2">
                                                        {monitoring.map(perm => (
                                                            <span key={perm.id} className="bg-gray-100 dark:bg-[#374151] text-gray-700 dark:text-[#e5e7eb] px-3 py-1.5 rounded-full text-xs font-medium inline-flex items-center gap-1">
                                                                {perm.name}
                                                                {perm.tier === 'premium' && <span className="text-[10px]">✨</span>}
                                                            </span>
                                                        ))}
                                                    </div>
                                                </div>
                                            )}
                                            {management.length > 0 && (
                                                <div>
                                                    <h4 className="m-0 mb-3 text-gray-700 dark:text-[#e5e7eb] text-sm font-semibold">⚙️ Management</h4>
                                                    <div className="flex flex-wrap gap-2">
                                                        {management.map(perm => (
                                                            <span key={perm.id} className="bg-gray-100 dark:bg-[#374151] text-gray-700 dark:text-[#e5e7eb] px-3 py-1.5 rounded-full text-xs font-medium inline-flex items-center gap-1">
                                                                {perm.name}
                                                                {perm.tier === 'premium' && <span className="text-[10px]">✨</span>}
                                                            </span>
                                                        ))}
                                                    </div>
                                                </div>
                                            )}
                                        </>
                                    );
                                })()
                            ) : (
                                <span className="text-gray-400 italic">No permissions - contact your admin</span>
                            )}
                        </div>
                    </div>
                </div>
            </div>

            <div className="bg-white dark:bg-[#1a1a2e] border border-gray-200 dark:border-transparent rounded-lg p-8 mb-8 shadow-sm dark:shadow-none">
                <h2 className="m-0 mb-6 text-xl font-semibold text-gray-900 dark:text-white">Change Password</h2>
                <form onSubmit={handleChangePassword} className="max-w-md">
                    <div className="mb-5">
                        <label className="block mb-2 text-gray-500 dark:text-[#ccc] font-medium text-sm">Current Password</label>
                        <input
                            type="password"
                            name="currentPassword"
                            required
                            className="w-full p-2.5 bg-gray-50 dark:bg-[#16213e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:border-primary focus:outline-none transition-colors"
                        />
                    </div>
                    <div className="mb-5">
                        <label className="block mb-2 text-gray-500 dark:text-[#ccc] font-medium text-sm">New Password</label>
                        <input
                            type="password"
                            name="newPassword"
                            required
                            className="w-full p-2.5 bg-gray-50 dark:bg-[#16213e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:border-primary focus:outline-none transition-colors"
                        />
                    </div>
                    <div className="mb-5">
                        <label className="block mb-2 text-gray-500 dark:text-[#ccc] font-medium text-sm">Confirm New Password</label>
                        <input
                            type="password"
                            name="confirmPassword"
                            required
                            className="w-full p-2.5 bg-gray-50 dark:bg-[#16213e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:border-primary focus:outline-none transition-colors"
                        />
                    </div>
                    <div>
                        <button
                            type="submit"
                            className="bg-primary hover:bg-blue-600 disabled:opacity-70 disabled:cursor-not-allowed text-white px-5 py-2.5 rounded-md font-medium cursor-pointer text-sm transition-colors"
                            disabled={loading}
                        >
                            {loading ? 'Updating...' : 'Update Password'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
};
