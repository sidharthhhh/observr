import React, { useState, useEffect } from 'react';
import { useAdminStore, type Organization, type AdminUser } from '../../stores/adminStore';
import { toast } from 'react-hot-toast';
import { Users, Building, Shield, Key } from 'lucide-react';

export const AdminSettings: React.FC = () => {
    const {
        organizations,
        fetchOrganizations,
        updateOrganization,
        users, // We'll assume users filtering happens here or we fetch details
        fetchAllUsers,
        resetUserPassword,
        loading
    } = useAdminStore();

    const [selectedOrgId, setSelectedOrgId] = useState<number | null>(null);
    const [orgData, setOrgData] = useState({
        name: '',
        website: '',
        description: '',
        tier: 'basic',
        max_users: 50,
    });

    // User Management State
    const [filteredUsers, setFilteredUsers] = useState<AdminUser[]>([]);
    const [passwordModalOpen, setPasswordModalOpen] = useState(false);
    const [selectedUserForPassword, setSelectedUserForPassword] = useState<AdminUser | null>(null);
    const [newPassword, setNewPassword] = useState('');

    useEffect(() => {
        fetchOrganizations();
        fetchAllUsers();
    }, []);

    useEffect(() => {
        if (selectedOrgId && organizations.length > 0) {
            const org = organizations.find(o => o.id === selectedOrgId);
            if (org) {
                setOrgData({
                    name: org.name,
                    website: org.website || '',
                    description: org.description || '',
                    tier: org.tier,
                    max_users: org.max_users
                });
                // Filter users for this org
                setFilteredUsers(users.filter(u => u.organization_id === selectedOrgId));
            }
        }
    }, [selectedOrgId, organizations, users]);

    const handleOrgUpdate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!selectedOrgId) return;

        try {
            await updateOrganization(selectedOrgId, orgData);
            toast.success('Organization updated successfully');
        } catch (error) {
            toast.error('Failed to update organization');
        }
    };

    const handlePasswordReset = async () => {
        if (!selectedUserForPassword || !newPassword) return;

        try {
            await resetUserPassword(selectedUserForPassword.id, newPassword);
            toast.success('Password reset successfully');
            setPasswordModalOpen(false);
            setNewPassword('');
            setSelectedUserForPassword(null);
        } catch (error) {
            toast.error('Failed to reset password');
        }
    };

    return (
        <div className="admin-settings p-6 max-w-6xl mx-auto">
            <div className="mb-8">
                <h2 className="text-2xl font-bold text-white mb-2">⚙️ Admin Settings</h2>
                <p className="text-gray-400">Manage organizations and security settings</p>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                {/* Organization Selector */}
                <div className="md:col-span-1">
                    <div className="bg-[#1a1a2e] rounded-xl border border-[#2a2a3e] p-4">
                        <h3 className="text-lg font-semibold text-white mb-4 flex items-center gap-2">
                            <Building size={20} className="text-blue-400" />
                            Select Organization
                        </h3>
                        <div className="space-y-2 max-h-[600px] overflow-y-auto custom-scrollbar">
                            {organizations.map(org => (
                                <button
                                    key={org.id}
                                    onClick={() => setSelectedOrgId(org.id)}
                                    className={`w-full text-left p-3 rounded-lg transition-colors flex items-center justify-between group ${selectedOrgId === org.id
                                            ? 'bg-blue-600/20 border-blue-500/50 text-white'
                                            : 'hover:bg-gray-800 text-gray-300'
                                        }`}
                                >
                                    <div>
                                        <div className="font-medium">{org.name}</div>
                                        <div className="text-xs opacity-60 mt-1">{org.tier} • {org.user_count} Users</div>
                                    </div>
                                    {selectedOrgId === org.id && <div className="w-2 h-2 rounded-full bg-blue-500" />}
                                </button>
                            ))}
                        </div>
                    </div>
                </div>

                {/* Main Content Area */}
                <div className="md:col-span-2">
                    {selectedOrgId ? (
                        <div className="space-y-6">
                            {/* Organization Details Form */}
                            <div className="bg-[#1a1a2e] rounded-xl border border-[#2a2a3e] p-6">
                                <h3 className="text-xl font-semibold text-white mb-6">Organization Details</h3>
                                <form onSubmit={handleOrgUpdate} className="space-y-4">
                                    <div className="grid grid-cols-2 gap-4">
                                        <div>
                                            <label className="block text-sm font-medium text-gray-400 mb-1">Name</label>
                                            <input
                                                type="text"
                                                value={orgData.name}
                                                onChange={(e) => setOrgData({ ...orgData, name: e.target.value })}
                                                className="w-full bg-[#0f0f1e] text-white border border-[#2a2a3e] rounded-lg p-2.5 focus:border-blue-500 focus:outline-none"
                                            />
                                        </div>
                                        <div>
                                            <label className="block text-sm font-medium text-gray-400 mb-1">Website</label>
                                            <input
                                                type="text"
                                                value={orgData.website}
                                                onChange={(e) => setOrgData({ ...orgData, website: e.target.value })}
                                                className="w-full bg-[#0f0f1e] text-white border border-[#2a2a3e] rounded-lg p-2.5 focus:border-blue-500 focus:outline-none"
                                            />
                                        </div>
                                    </div>

                                    <div className="grid grid-cols-2 gap-4">
                                        <div>
                                            <label className="block text-sm font-medium text-gray-400 mb-1">Tier</label>
                                            <select
                                                value={orgData.tier}
                                                onChange={(e) => setOrgData({ ...orgData, tier: e.target.value })}
                                                className="w-full bg-[#0f0f1e] text-white border border-[#2a2a3e] rounded-lg p-2.5 focus:border-blue-500 focus:outline-none"
                                            >
                                                <option value="basic">Basic</option>
                                                <option value="premium">Premium</option>
                                            </select>
                                        </div>
                                        <div>
                                            <label className="block text-sm font-medium text-gray-400 mb-1">Max Users</label>
                                            <input
                                                type="number"
                                                value={orgData.max_users}
                                                onChange={(e) => setOrgData({ ...orgData, max_users: parseInt(e.target.value) })}
                                                className="w-full bg-[#0f0f1e] text-white border border-[#2a2a3e] rounded-lg p-2.5 focus:border-blue-500 focus:outline-none"
                                            />
                                        </div>
                                    </div>

                                    <div>
                                        <label className="block text-sm font-medium text-gray-400 mb-1">Description</label>
                                        <textarea
                                            value={orgData.description}
                                            onChange={(e) => setOrgData({ ...orgData, description: e.target.value })}
                                            rows={3}
                                            className="w-full bg-[#0f0f1e] text-white border border-[#2a2a3e] rounded-lg p-2.5 focus:border-blue-500 focus:outline-none"
                                        />
                                    </div>

                                    <div className="flex justify-end pt-4">
                                        <button
                                            type="submit"
                                            className="px-6 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors"
                                            disabled={loading}
                                        >
                                            {loading ? 'Saving...' : 'Save Changes'}
                                        </button>
                                    </div>
                                </form>
                            </div>

                            {/* Users & Passwords Section */}
                            <div className="bg-[#1a1a2e] rounded-xl border border-[#2a2a3e] p-6">
                                <h3 className="text-xl font-semibold text-white mb-6 flex items-center gap-2">
                                    <Shield size={20} className="text-green-400" />
                                    Access Management
                                </h3>

                                <div className="overflow-x-auto">
                                    <table className="w-full text-left border-collapse">
                                        <thead>
                                            <tr className="border-b border-[#2a2a3e] text-gray-400 text-sm">
                                                <th className="py-3 px-4">User</th>
                                                <th className="py-3 px-4">Role</th>
                                                <th className="py-3 px-4">Status</th>
                                                <th className="py-3 px-4 text-right">Actions</th>
                                            </tr>
                                        </thead>
                                        <tbody>
                                            {filteredUsers.length > 0 ? filteredUsers.map(user => (
                                                <tr key={user.id} className="border-b border-[#2a2a3e]/50 hover:bg-white/5">
                                                    <td className="py-3 px-4">
                                                        <div className="text-white font-medium">{user.full_name}</div>
                                                        <div className="text-xs text-gray-500">{user.email}</div>
                                                    </td>
                                                    <td className="py-3 px-4">
                                                        <span className="bg-purple-500/20 text-purple-300 px-2 py-1 rounded text-xs border border-purple-500/30">
                                                            {user.roles?.[0]?.name || 'User'}
                                                        </span>
                                                    </td>
                                                    <td className="py-3 px-4">
                                                        <span className={`px-2 py-1 rounded text-xs border ${user.is_active ? 'bg-green-500/20 text-green-300 border-green-500/30' : 'bg-red-500/20 text-red-300 border-red-500/30'}`}>
                                                            {user.is_active ? 'Active' : 'Inactive'}
                                                        </span>
                                                    </td>
                                                    <td className="py-3 px-4 text-right">
                                                        <button
                                                            onClick={() => {
                                                                setSelectedUserForPassword(user);
                                                                setPasswordModalOpen(true);
                                                            }}
                                                            className="text-gray-400 hover:text-white transition-colors bg-[#2a2a3e] hover:bg-[#3a3a4e] px-3 py-1.5 rounded text-sm flex items-center gap-2 ml-auto"
                                                        >
                                                            <Key size={14} /> Reset Password
                                                        </button>
                                                    </td>
                                                </tr>
                                            )) : (
                                                <tr>
                                                    <td colSpan={4} className="py-8 text-center text-gray-500">
                                                        No users found for this organization
                                                    </td>
                                                </tr>
                                            )}
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        </div>
                    ) : (
                        <div className="h-full flex flex-col items-center justify-center p-12 text-center text-gray-500 bg-[#1a1a2e] rounded-xl border border-[#2a2a3e] border-dashed">
                            <Building size={48} className="mb-4 opacity-50" />
                            <h3 className="text-lg font-medium text-gray-400 mb-1">No Organization Selected</h3>
                            <p className="text-sm">Select an organization from the list to view details and manage access.</p>
                        </div>
                    )}
                </div>
            </div>

            {/* Password Reset Modal */}
            {passwordModalOpen && selectedUserForPassword && (
                <div className="fixed inset-0 bg-black/80 flex items-center justify-center z-50 p-4 backdrop-blur-sm">
                    <div className="bg-[#1a1a2e] border border-[#2a2a3e] rounded-xl max-w-md w-full p-6 shadow-2xl animate-in fade-in zoom-in duration-200">
                        <h3 className="text-xl font-bold text-white mb-2">Reset Password</h3>
                        <p className="text-gray-400 mb-6 font-light">
                            Enter a new password for <strong className="text-white font-medium">{selectedUserForPassword.full_name}</strong>
                        </p>

                        <input
                            type="text"
                            value={newPassword}
                            onChange={(e) => setNewPassword(e.target.value)}
                            placeholder="New secure password"
                            className="w-full bg-[#0f0f1e] text-white border border-[#2a2a3e] rounded-lg p-3 mb-6 focus:border-blue-500 focus:outline-none font-mono tracking-wide"
                            autoFocus
                        />

                        <div className="flex justify-end gap-3">
                            <button
                                onClick={() => {
                                    setPasswordModalOpen(false);
                                    setNewPassword('');
                                    setSelectedUserForPassword(null);
                                }}
                                className="px-4 py-2 text-gray-400 hover:text-white hover:bg-[#2a2a3e] rounded-lg transition-colors"
                            >
                                Cancel
                            </button>
                            <button
                                onClick={handlePasswordReset}
                                disabled={!newPassword}
                                className="px-4 py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 disabled:cursor-not-allowed text-white rounded-lg font-medium transition-colors shadow-lg shadow-blue-900/20"
                            >
                                Update Password
                            </button>
                        </div>
                    </div>
                </div>
            )}

            <style>{`
                .custom-scrollbar::-webkit-scrollbar {
                    width: 6px;
                }
                .custom-scrollbar::-webkit-scrollbar-track {
                    background: transparent;
                }
                .custom-scrollbar::-webkit-scrollbar-thumb {
                    background: #2a2a3e;
                    border-radius: 3px;
                }
                .custom-scrollbar::-webkit-scrollbar-thumb:hover {
                    background: #3a3a4e;
                }
            `}</style>
        </div>
    );
};
