import React, { useState, useEffect } from 'react';
import { useSettingsStore, type User } from '../../stores/settingsStore';
import { useAuthStore } from '../../stores/authStore';

export const UsersTab: React.FC = () => {
    const { users, roles, loading, fetchUsers, fetchRoles, inviteUser, updateUserRoles, updateUser, deleteUser } = useSettingsStore();
    const [showInviteModal, setShowInviteModal] = useState(false);
    const [selectedUser, setSelectedUser] = useState<User | null>(null);
    const [showEditRolesModal, setShowEditRolesModal] = useState(false);

    const [tempPassword, setTempPassword] = useState<string | null>(null);
    const [justInvitedEmail, setJustInvitedEmail] = useState<string | null>(null);

    useEffect(() => {
        fetchUsers();
        fetchRoles();
    }, []);

    const handleInviteUser = async (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const formData = new FormData(e.currentTarget);
        const email = formData.get('email') as string;
        const fullName = formData.get('fullName') as string;
        const roleIds = Array.from(formData.getAll('roles')).map(Number);

        try {
            await inviteUser(email, fullName, roleIds);
            setShowInviteModal(false);
            e.currentTarget.reset();

            // Show success modal
            setJustInvitedEmail(email);
            setTempPassword('email-sent'); // Using this to trigger modal for now, will refactor modal content next
        } catch (error) {
            console.error('Failed to invite user:', error);
        }
    };

    const handleUpdateUserRoles = async (userId: number, roleIds: number[]) => {
        try {
            await updateUserRoles(userId, roleIds);
            setShowEditRolesModal(false);
            setSelectedUser(null);
        } catch (error) {
            console.error('Failed to update user roles:', error);
        }
    };

    const handleToggleActive = async (user: User) => {
        try {
            await updateUser(user.id, user.full_name, !user.is_active);
        } catch (error) {
            console.error('Failed to toggle user status:', error);
        }
    };

    const handleDeleteUser = async (userId: number) => {
        if (confirm('Are you sure you want to deactivate this user?')) {
            try {
                await deleteUser(userId);
            } catch (error) {
                console.error('Failed to delete user:', error);
            }
        }
    };

    const copyToClipboard = (text: string) => {
        navigator.clipboard.writeText(text);
        alert('Password copied to clipboard!');
    };

    return (
        <div className="py-5">
            <div className="flex justify-between items-center mb-6">
                <h2 className="m-0 text-xl font-semibold text-gray-900 dark:text-white">Users</h2>
                <button
                    className="bg-primary hover:bg-blue-600 text-white px-5 py-2.5 rounded-md font-medium cursor-pointer border-0 transition-colors"
                    onClick={() => setShowInviteModal(true)}
                >
                    Invite User
                </button>
            </div>

            {loading ? (
                <div className="p-10 text-center text-gray-500 dark:text-[#ccc]">Loading users...</div>
            ) : (
                <div className="bg-white dark:bg-[#1a1a2e] border border-gray-200 dark:border-transparent rounded-lg overflow-hidden shadow-sm dark:shadow-none">
                    <table className="w-full border-collapse">
                        <thead>
                            <tr>
                                <th className="bg-gray-50 dark:bg-[#16213e] p-3 text-left font-semibold text-gray-700 dark:text-white border-b border-gray-200 dark:border-none">Name</th>
                                <th className="bg-gray-50 dark:bg-[#16213e] p-3 text-left font-semibold text-gray-700 dark:text-white border-b border-gray-200 dark:border-none">Email</th>
                                <th className="bg-gray-50 dark:bg-[#16213e] p-3 text-left font-semibold text-gray-700 dark:text-white border-b border-gray-200 dark:border-none">Roles</th>
                                <th className="bg-gray-50 dark:bg-[#16213e] p-3 text-left font-semibold text-gray-700 dark:text-white border-b border-gray-200 dark:border-none">Status</th>
                                <th className="bg-gray-50 dark:bg-[#16213e] p-3 text-left font-semibold text-gray-700 dark:text-white border-b border-gray-200 dark:border-none">Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {users.map((user) => (
                                <tr key={user.id} className="border-t border-gray-100 dark:border-[#2a2a3e]">
                                    <td className="p-3 text-gray-700 dark:text-[#ccc]">{user.full_name || '-'}</td>
                                    <td className="p-3 text-gray-700 dark:text-[#ccc]">{user.email}</td>
                                    <td className="p-3 text-gray-700 dark:text-[#ccc]">
                                        <div className="flex gap-1.5 flex-wrap">
                                            {user.roles?.map((role) => (
                                                <span key={role.id} className="bg-gray-200 dark:bg-[#4a5568] px-2 py-0.5 rounded-full text-xs font-medium text-gray-700 dark:text-white">
                                                    {role.name}
                                                </span>
                                            )) || '-'}
                                        </div>
                                    </td>
                                    <td className="p-3 text-gray-700 dark:text-[#ccc]">
                                        <span className={`px-3 py-1 rounded-full text-xs font-medium text-white
                                            ${user.is_active ? 'bg-emerald-500' : 'bg-red-500'}`}>
                                            {user.is_active ? 'Active' : 'Inactive'}
                                        </span>
                                    </td>
                                    <td className="p-3 text-gray-700 dark:text-[#ccc]">
                                        <button
                                            className="bg-gray-200 dark:bg-[#374151] hover:bg-gray-300 dark:hover:bg-[#4b5563] text-gray-700 dark:text-white px-3 py-1.5 rounded border-0 cursor-pointer mr-1.5 text-xs transition-colors"
                                            onClick={() => {
                                                setSelectedUser(user);
                                                setShowEditRolesModal(true);
                                            }}
                                        >
                                            Edit Roles
                                        </button>
                                        <button
                                            className="bg-gray-200 dark:bg-[#374151] hover:bg-gray-300 dark:hover:bg-[#4b5563] text-gray-700 dark:text-white px-3 py-1.5 rounded border-0 cursor-pointer text-xs transition-colors"
                                            onClick={() => handleToggleActive(user)}
                                        >
                                            {user.is_active ? 'Deactivate' : 'Activate'}
                                        </button>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}

            {/* Invite User Modal */}
            {showInviteModal && (
                <div className="fixed inset-0 bg-black/75 flex items-center justify-center z-[1000] p-4" onClick={() => setShowInviteModal(false)}>
                    <div className="bg-white dark:bg-[#1a1a2e] p-8 rounded-xl w-full max-w-[500px] shadow-lg" onClick={(e) => e.stopPropagation()}>
                        <h3 className="mt-0 mb-5 text-xl font-semibold text-gray-900 dark:text-white">Invite User</h3>
                        <form onSubmit={handleInviteUser}>
                            <div className="mb-5">
                                <label className="block mb-2 text-gray-700 dark:text-[#ccc] font-medium text-sm">Email</label>
                                <input
                                    type="email"
                                    name="email"
                                    required
                                    className="w-full p-2.5 bg-gray-50 dark:bg-[#16213e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white focus:border-primary focus:outline-none transition-colors"
                                />
                            </div>
                            <div className="mb-5">
                                <label className="block mb-2 text-gray-700 dark:text-[#ccc] font-medium text-sm">Full Name</label>
                                <input
                                    type="text"
                                    name="fullName"
                                    required
                                    className="w-full p-2.5 bg-gray-50 dark:bg-[#16213e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white focus:border-primary focus:outline-none transition-colors"
                                />
                            </div>
                            <div className="mb-5">
                                <label className="block mb-2 text-gray-700 dark:text-[#ccc] font-medium text-sm">Roles</label>
                                <div className="flex flex-col gap-2.5">
                                    {roles.map((role) => (
                                        <label key={role.id} className="flex items-center gap-2.5 text-gray-700 dark:text-[#ccc] cursor-pointer text-sm">
                                            <input
                                                type="checkbox"
                                                name="roles"
                                                value={role.id}
                                                className="w-4 h-4 cursor-pointer accent-primary"
                                            />
                                            {role.name}
                                        </label>
                                    ))}
                                </div>
                            </div>
                            <div className="flex justify-end gap-2.5 mt-5">
                                <button
                                    type="button"
                                    onClick={() => setShowInviteModal(false)}
                                    className="px-5 py-2.5 bg-gray-200 dark:bg-[#374151] hover:bg-gray-300 dark:hover:bg-[#4b5563] text-gray-800 dark:text-white border-0 rounded-md cursor-pointer font-medium transition-colors"
                                >
                                    Cancel
                                </button>
                                <button type="submit" className="px-5 py-2.5 bg-primary hover:bg-blue-600 text-white border-0 rounded-md cursor-pointer font-medium transition-colors">
                                    Invite
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {/* Success Modal */}
            {tempPassword && (
                <div className="fixed inset-0 bg-black/75 flex items-center justify-center z-[1000] p-4 text-center">
                    <div className="bg-white dark:bg-[#1a1a2e] p-8 rounded-xl w-full max-w-[500px] shadow-lg" onClick={(e) => e.stopPropagation()}>
                        <div className="w-16 h-16 bg-emerald-500 text-white rounded-full flex items-center justify-center text-3xl mx-auto mb-5">
                            ✉️
                        </div>
                        <h3 className="mt-0 mb-4 text-xl font-semibold text-gray-900 dark:text-white">Invitation Sent</h3>
                        <p className="text-gray-600 dark:text-gray-300 mb-2">An invitation email has been sent to <strong className="text-gray-900 dark:text-white">{justInvitedEmail}</strong>.</p>
                        <p className="text-gray-500 dark:text-gray-400 text-sm mb-6">They will receive instructions to set their password.</p>

                        <div className="flex justify-center">
                            <button
                                className="px-5 py-2.5 bg-primary hover:bg-blue-600 text-white border-0 rounded-md cursor-pointer font-medium transition-colors"
                                onClick={() => {
                                    setTempPassword(null);
                                    setJustInvitedEmail(null);
                                }}
                            >
                                Done
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {/* Edit Roles Modal */}
            {showEditRolesModal && selectedUser && (
                <div className="fixed inset-0 bg-black/75 flex items-center justify-center z-[1000] p-4" onClick={() => setShowEditRolesModal(false)}>
                    <div className="bg-white dark:bg-[#1a1a2e] p-8 rounded-xl w-full max-w-[500px] shadow-lg" onClick={(e) => e.stopPropagation()}>
                        <h3 className="mt-0 mb-5 text-xl font-semibold text-gray-900 dark:text-white">Edit Roles for {selectedUser.email}</h3>
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                const formData = new FormData(e.currentTarget);
                                const roleIds = Array.from(formData.getAll('roles')).map(Number);
                                handleUpdateUserRoles(selectedUser.id, roleIds);
                            }}
                        >
                            <div className="mb-5">
                                <div className="flex flex-col gap-2.5">
                                    {roles.map((role) => (
                                        <label key={role.id} className="flex items-center gap-2.5 text-gray-700 dark:text-[#ccc] cursor-pointer text-sm">
                                            <input
                                                type="checkbox"
                                                name="roles"
                                                value={role.id}
                                                defaultChecked={selectedUser.roles?.some((r) => r.id === role.id)}
                                                className="w-4 h-4 cursor-pointer accent-primary"
                                            />
                                            {role.name}
                                        </label>
                                    ))}
                                </div>
                            </div>
                            <div className="flex justify-end gap-2.5 mt-5">
                                <button
                                    type="button"
                                    onClick={() => setShowEditRolesModal(false)}
                                    className="px-5 py-2.5 bg-gray-200 dark:bg-[#374151] hover:bg-gray-300 dark:hover:bg-[#4b5563] text-gray-800 dark:text-white border-0 rounded-md cursor-pointer font-medium transition-colors"
                                >
                                    Cancel
                                </button>
                                <button type="submit" className="px-5 py-2.5 bg-primary hover:bg-blue-600 text-white border-0 rounded-md cursor-pointer font-medium transition-colors">
                                    Update
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </div>
    );
};
