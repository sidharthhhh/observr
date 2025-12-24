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
        <div className="users-tab">
            <div className="tab-header">
                <h2>Users</h2>
                <button className="btn-primary" onClick={() => setShowInviteModal(true)}>
                    Invite User
                </button>
            </div>

            {loading ? (
                <div className="loading">Loading users...</div>
            ) : (
                <div className="users-table">
                    <table>
                        <thead>
                            <tr>
                                <th>Name</th>
                                <th>Email</th>
                                <th>Roles</th>
                                <th>Status</th>
                                <th>Actions</th>
                            </tr>
                        </thead>
                        <tbody>
                            {users.map((user) => (
                                <tr key={user.id}>
                                    <td>{user.full_name || '-'}</td>
                                    <td>{user.email}</td>
                                    <td>
                                        <div className="roles-badges">
                                            {user.roles?.map((role) => (
                                                <span key={role.id} className="badge">
                                                    {role.name}
                                                </span>
                                            )) || '-'}
                                        </div>
                                    </td>
                                    <td>
                                        <span className={`status ${user.is_active ? 'active' : 'inactive'}`}>
                                            {user.is_active ? 'Active' : 'Inactive'}
                                        </span>
                                    </td>
                                    <td>
                                        <button
                                            className="btn-small"
                                            onClick={() => {
                                                setSelectedUser(user);
                                                setShowEditRolesModal(true);
                                            }}
                                        >
                                            Edit Roles
                                        </button>
                                        <button
                                            className="btn-small"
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
                <div className="modal-overlay" onClick={() => setShowInviteModal(false)}>
                    <div className="modal-content" onClick={(e) => e.stopPropagation()}>
                        <h3>Invite User</h3>
                        <form onSubmit={handleInviteUser}>
                            <div className="form-group">
                                <label>Email</label>
                                <input type="email" name="email" required />
                            </div>
                            <div className="form-group">
                                <label>Full Name</label>
                                <input type="text" name="fullName" required />
                            </div>
                            <div className="form-group">
                                <label>Roles</label>
                                <div className="checkbox-group">
                                    {roles.map((role) => (
                                        <label key={role.id} className="checkbox-label">
                                            <input type="checkbox" name="roles" value={role.id} />
                                            {role.name}
                                        </label>
                                    ))}
                                </div>
                            </div>
                            <div className="modal-actions">
                                <button type="button" onClick={() => setShowInviteModal(false)}>
                                    Cancel
                                </button>
                                <button type="submit" className="btn-primary">
                                    Invite
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {/* Success Modal */}
            {tempPassword && (
                <div className="modal-overlay">
                    <div className="modal-content success-modal" onClick={(e) => e.stopPropagation()}>
                        <div className="success-icon">✉️</div>
                        <h3>Invitation Sent</h3>
                        <p>An invitation email has been sent to <strong>{justInvitedEmail}</strong>.</p>
                        <p className="info-text">They will receive instructions to set their password.</p>

                        <div className="modal-actions center">
                            <button
                                className="btn-primary"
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
                <div className="modal-overlay" onClick={() => setShowEditRolesModal(false)}>
                    <div className="modal-content" onClick={(e) => e.stopPropagation()}>
                        <h3>Edit Roles for {selectedUser.email}</h3>
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                const formData = new FormData(e.currentTarget);
                                const roleIds = Array.from(formData.getAll('roles')).map(Number);
                                handleUpdateUserRoles(selectedUser.id, roleIds);
                            }}
                        >
                            <div className="form-group">
                                <div className="checkbox-group">
                                    {roles.map((role) => (
                                        <label key={role.id} className="checkbox-label">
                                            <input
                                                type="checkbox"
                                                name="roles"
                                                value={role.id}
                                                defaultChecked={selectedUser.roles?.some((r) => r.id === role.id)}
                                            />
                                            {role.name}
                                        </label>
                                    ))}
                                </div>
                            </div>
                            <div className="modal-actions">
                                <button type="button" onClick={() => setShowEditRolesModal(false)}>
                                    Cancel
                                </button>
                                <button type="submit" className="btn-primary">
                                    Update
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            <style>{`
                .users-tab {
                    padding: 20px;
                }

                .tab-header {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    margin-bottom: 20px;
                }

                .users-table {
                    background: #1a1a2e;
                    border-radius: 8px;
                    overflow: hidden;
                }

                table {
                    width: 100%;
                    border-collapse: collapse;
                }

                th {
                    background: #16213e;
                    padding: 12px;
                    text-align: left;
                    font-weight: 600;
                    color: #fff;
                }

                td {
                    padding: 12px;
                    border-top: 1px solid #2a2a3e;
                    color: #ccc;
                }

                .roles-badges {
                    display: flex;
                    gap: 5px;
                    flex-wrap: wrap;
                }

                .badge {
                    background: #4a5568;
                    padding: 2px 8px;
                    border-radius: 12px;
                    font-size: 12px;
                    color: #fff;
                }

                .status {
                    padding: 4px 12px;
                    border-radius: 12px;
                    font-size: 12px;
                    font-weight: 500;
                }

                .status.active {
                    background: #10b981;
                    color: #fff;
                }

                .status.inactive {
                    background: #ef4444;
                    color: #fff;
                }

                .btn-primary {
                    background: #3b82f6;
                    color: white;
                    padding: 10px 20px;
                    border: none;
                    border-radius: 6px;
                    cursor: pointer;
                    font-weight: 500;
                }

                .btn-primary:hover {
                    background: #2563eb;
                }

                .btn-small {
                    background: #374151;
                    color: white;
                    padding: 6px 12px;
                    border: none;
                    border-radius: 4px;
                    cursor: pointer;
                    margin-right: 5px;
                    font-size: 13px;
                }

                .btn-small:hover {
                    background: #4b5563;
                }

                .modal-overlay {
                    position: fixed;
                    top: 0;
                    left: 0;
                    right: 0;
                    bottom: 0;
                    background: rgba(0, 0, 0, 0.75);
                    display: flex;
                    align-items: center;
                    justify-content: center;
                    z-index: 1000;
                }

                .modal-content {
                    background: #1a1a2e;
                    padding: 30px;
                    border-radius: 12px;
                    min-width: 400px;
                    max-width: 500px;
                }

                .modal-content h3 {
                    margin-top: 0;
                    margin-bottom: 20px;
                    color: #fff;
                }

                .form-group {
                    margin-bottom: 20px;
                }

                .form-group label {
                    display: block;
                    margin-bottom: 8px;
                    color: #ccc;
                    font-weight: 500;
                }

                .form-group input[type="text"],
                .form-group input[type="email"] {
                    width: 100%;
                    padding: 10px;
                    background: #16213e;
                    border: 1px solid #2a2a3e;
                    border-radius: 6px;
                    color: #fff;
                }

                .checkbox-group {
                    display: flex;
                    flex-direction: column;
                    gap: 10px;
                }

                .checkbox-label {
                    display: flex;
                    align-items: center;
                    gap: 10px;
                    color: #ccc;
                    cursor: pointer;
                }

                .checkbox-label input[type="checkbox"] {
                    width: 18px;
                    height: 18px;
                    cursor: pointer;
                }

                .modal-actions {
                    display: flex;
                    justify-content: flex-end;
                    gap: 10px;
                    margin-top: 20px;
                }

                .modal-actions.center {
                    justify-content: center;
                }

                .modal-actions button {
                    padding: 10px 20px;
                    border: none;
                    border-radius: 6px;
                    cursor: pointer;
                    font-weight: 500;
                }

                .modal-actions button:not(.btn-primary) {
                    background: #374151;
                    color: white;
                }

                .modal-actions button:not(.btn-primary):hover {
                    background: #4b5563;
                }

                .loading {
                    padding: 40px;
                    text-align: center;
                    color: #ccc;
                }

                /* Success Modal Styles */
                .success-modal {
                    text-align: center;
                }

                .success-icon {
                    width: 60px;
                    height: 60px;
                    background: #10b981;
                    color: white;
                    border-radius: 50%;
                    display: flex;
                    align-items: center;
                    justify-content: center;
                    font-size: 30px;
                    margin: 0 auto 20px;
                }

                .warning-text {
                    color: #fbbf24;
                    font-size: 14px;
                    margin: 10px 0;
                }

                .password-display {
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 8px;
                    padding: 15px;
                    margin: 20px 0;
                    display: flex;
                    align-items: center;
                    justify-content: space-between;
                }

                .password-display code {
                    font-family: monospace;
                    font-size: 18px;
                    color: #10b981;
                    font-weight: bold;
                }

                .btn-copy {
                    background: #374151;
                    color: white;
                    border: none;
                    padding: 5px 10px;
                    border-radius: 4px;
                    cursor: pointer;
                    font-size: 12px;
                }

                .btn-copy:hover {
                    background: #4b5563;
                }
            `}</style>
        </div>
    );
};
