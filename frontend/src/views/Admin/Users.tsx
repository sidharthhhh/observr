import React, { useEffect, useState } from 'react';
import { useAdminStore } from '../../stores/adminStore';
import { useSettingsStore } from '../../stores/settingsStore';
import { toast } from 'react-hot-toast';
import type { Organization } from '../../stores/adminStore';

export const Users: React.FC = () => {
    const { users, organizations, loading, fetchAllUsers, fetchOrganizations, createUser, deleteUser, makeOrgAdmin, removeOrgAdmin } = useAdminStore();
    const { roles } = useSettingsStore();
    const [showCreateModal, setShowCreateModal] = useState(false);
    const [filterOrg, setFilterOrg] = useState<number | null>(null);
    const [formData, setFormData] = useState({
        email: '',
        full_name: '',
        organization_id: 0,
        password: '',
        role_ids: [] as number[],
    });
    const [tempPassword, setTempPassword] = useState('');

    useEffect(() => {
        fetchAllUsers();
        fetchOrganizations();
    }, []);

    const filteredUsers = filterOrg
        ? users.filter((u) => u.organization_id === filterOrg)
        : users;

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            await createUser(formData);
            setTempPassword('sent'); // Trigger success view
            toast.success('User created and invited');
            setTimeout(() => {
                setShowCreateModal(false);
                setTempPassword('');
                setFormData({
                    email: '',
                    full_name: '',
                    organization_id: 0,
                    password: '',
                    role_ids: [],
                });
            }, 3000);
        } catch (error) {
            toast.error('Failed to create user');
        }
    };

    return (
        <div className="users">
            <div className="page-header">
                <div>
                    <h1>Users</h1>
                    <p className="subtitle">Manage users across all organizations</p>
                </div>
                <button onClick={() => setShowCreateModal(true)} className="create-btn">
                    + Create User
                </button>
            </div>

            {/* Filters */}
            <div className="filters">
                <select
                    value={filterOrg || ''}
                    onChange={e => setFilterOrg(e.target.value ? parseInt(e.target.value) : null)}
                    className="filter-select"
                >
                    <option value="">All Organizations</option>
                    {organizations.map((org: Organization) => (
                        <option key={org.id} value={org.id}>{org.name}</option>
                    ))}
                </select>
            </div>

            {/* Users Table */}
            <div className="table-container">
                <table className="users-table">
                    <thead>
                        <tr>
                            <th>User</th>
                            <th>Organization</th>
                            <th>Roles</th>
                            <th>Status</th>
                            <th>Created</th>
                            <th>Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {filteredUsers.map((user) => (
                            <tr key={user.id}>
                                <td>
                                    <div className="user-cell">
                                        <div className="user-name">{user.full_name}</div>
                                        <div className="user-email">{user.email}</div>
                                    </div>
                                </td>
                                <td>{user.organization?.name}</td>
                                <td>
                                    <div className="roles">
                                        {user.roles?.map((role) => (
                                            <span key={role.id} className="role-badge">
                                                {role.name}
                                            </span>
                                        ))}
                                    </div>
                                </td>
                                <td>
                                    <span className={`status-badge ${user.is_active ? 'active' : 'inactive'}`}>
                                        {user.is_active ? 'Active' : 'Inactive'}
                                    </span>
                                </td>
                                <td>{new Date(user.created_at).toLocaleDateString()}</td>
                                <td>
                                    <div className="actions">
                                        {!user.roles?.some(r => r.name === 'admin' || r.name === 'super_admin') ? (
                                            <button
                                                onClick={() => {
                                                    if (window.confirm(`Promote ${user.full_name} to Organization Admin?`)) {
                                                        makeOrgAdmin(user.id)
                                                            .then(() => toast.success('User promoted to Org Admin'))
                                                            .catch(() => toast.error('Failed to promote user'));
                                                    }
                                                }}
                                                className="action-btn promote"
                                                title="Make Org Admin"
                                            >
                                                👑 Admin
                                            </button>
                                        ) : (
                                            <button
                                                onClick={() => {
                                                    if (window.confirm(`Remove admin privileges from ${user.full_name}?`)) {
                                                        removeOrgAdmin(user.id)
                                                            .then(() => toast.success('User demoted from Org Admin'))
                                                            .catch(() => toast.error('Failed to demote user'));
                                                    }
                                                }}
                                                className="action-btn demote"
                                                title="Remove Org Admin"
                                            >
                                                ⬇️ Demote
                                            </button>
                                        )}
                                        <button
                                            onClick={() => {
                                                if (window.confirm('Are you sure you want to delete this user? This action cannot be undone.')) {
                                                    deleteUser(user.id)
                                                        .then(() => toast.success('User deleted'))
                                                        .catch(() => toast.error('Failed to delete user'));
                                                }
                                            }}
                                            className="action-btn delete"
                                        >
                                            Delete
                                        </button>
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            {/* Create User Modal */}
            {showCreateModal && (
                <div className="modal-overlay" onClick={() => !tempPassword && setShowCreateModal(false)}>
                    <div className="modal" onClick={e => e.stopPropagation()}>
                        <h2>Create New User</h2>

                        {tempPassword ? (
                            <div className="temp-password-display">
                                <div className="success-icon">✉️</div>
                                <h3>User Created & Invited!</h3>
                                <p>An invitation email has been sent to the user.</p>
                                <p className="info-text">They will receive instructions to set their password.</p>
                            </div>
                        ) : (
                            <form onSubmit={handleCreate}>
                                <div className="form-group">
                                    <label>Email *</label>
                                    <input
                                        type="email"
                                        value={formData.email}
                                        onChange={e => setFormData({ ...formData, email: e.target.value })}
                                        required
                                        placeholder="user@example.com"
                                    />
                                </div>

                                <div className="form-group">
                                    <label>Full Name *</label>
                                    <input
                                        type="text"
                                        value={formData.full_name}
                                        onChange={e => setFormData({ ...formData, full_name: e.target.value })}
                                        required
                                        placeholder="John Doe"
                                    />
                                </div>

                                <div className="form-group">
                                    <label>Organization *</label>
                                    <select
                                        value={formData.organization_id}
                                        onChange={e => setFormData({ ...formData, organization_id: parseInt(e.target.value) })}
                                        required
                                    >
                                        <option value="">Select Organization</option>
                                        {organizations.map((org: Organization) => (
                                            <option key={org.id} value={org.id}>{org.name}</option>
                                        ))}
                                    </select>
                                </div>

                                <div className="form-group">
                                    <label>Password (leave empty to auto-generate)</label>
                                    <input
                                        type="password"
                                        value={formData.password}
                                        onChange={e => setFormData({ ...formData, password: e.target.value })}
                                        placeholder="Auto-generated if empty"
                                    />
                                </div>

                                <div className="modal-actions">
                                    <button type="button" onClick={() => setShowCreateModal(false)} className="cancel-btn">
                                        Cancel
                                    </button>
                                    <button type="submit" className="submit-btn">
                                        Create User
                                    </button>
                                </div>
                            </form>
                        )}
                    </div>
                </div>
            )}

            <style>{`
                .users {
                    width: 100%;
                }

                .page-header {
                    display: flex;
                    justify-content: space-between;
                    align-items: flex-start;
                    margin-bottom: 24px;
                }

                .page-header h1 {
                    margin: 0;
                    font-size: 32px;
                    font-weight: 700;
                }

                .subtitle {
                    margin: 8px 0 0 0;
                    color: #9ca3af;
                    font-size: 14px;
                }

                .create-btn {
                    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                    color: white;
                    border: none;
                    padding: 12px 24px;
                    border-radius: 8px;
                    font-weight: 600;
                    cursor: pointer;
                    box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
                }

                .filters {
                    margin-bottom: 24px;
                }

                .filter-select {
                    padding: 10px 16px;
                    background: #1a1a2e;
                    border: 1px solid #2a2a3e;
                    border-radius: 8px;
                    color: white;
                    font-size: 14px;
                    cursor: pointer;
                }

                .table-container {
                    background: #1a1a2e;
                    border: 1px solid #2a2a3e;
                    border-radius: 16px;
                    overflow: hidden;
                }

                .users-table {
                    width: 100%;
                    border-collapse: collapse;
                }

                .users-table thead {
                    background: #0f0f1e;
                }

                .users-table th {
                    padding: 16px;
                    text-align: left;
                    font-weight: 600;
                    color: #9ca3af;
                    font-size: 13px;
                    text-transform: uppercase;
                }

                .users-table td {
                    padding: 16px;
                    border-top: 1px solid #2a2a3e;
                }

                .user-cell {
                    display: flex;
                    flex-direction: column;
                    gap: 4px;
                }

                .user-name {
                    font-weight: 600;
                }

                .user-email {
                    font-size: 13px;
                    color: #9ca3af;
                }

                .roles {
                    display: flex;
                    gap: 6px;
                    flex-wrap: wrap;
                }

                .role-badge {
                    padding: 4px 10px;
                    background: rgba(102, 126, 234, 0.2);
                    color: #667eea;
                    border-radius: 10px;
                    font-size: 12px;
                    font-weight: 500;
                }

                .status-badge {
                    display: inline-block;
                    padding: 6px 16px;
                    border-radius: 20px;
                    font-size: 13px;
                    font-weight: 600;
                }

                .status-badge.active {
                    background: rgba(16, 185, 129, 0.2);
                    color: #10b981;
                }

                .status-badge.inactive {
                    background: rgba(107, 114, 128, 0.2);
                    color: #6b7280;
                }

                .actions {
                    display: flex;
                    gap: 8px;
                }

                .action-btn {
                    padding: 6px 12px;
                    border: none;
                    border-radius: 6px;
                    font-size: 13px;
                    font-weight: 500;
                    cursor: pointer;
                    transition: all 0.2s;
                }

                .action-btn.promote {
                    background: rgba(245, 158, 11, 0.2);
                    color: #f59e0b;
                }

                .action-btn.promote:hover {
                    background: rgba(245, 158, 11, 0.3);
                }

                .action-btn.demote {
                    background: rgba(107, 114, 128, 0.2);
                    color: #9ca3af;
                }

                .action-btn.demote:hover {
                    background: rgba(107, 114, 128, 0.3);
                }

                .action-btn.delete {
                    background: rgba(239, 68, 68, 0.2);
                    color: #ef4444;
                }

                .action-btn.delete:hover {
                    background: rgba(239, 68, 68, 0.3);
                }

                /* Modal */
                .modal-overlay {
                    position: fixed;
                    top: 0;
                    left: 0;
                    right: 0;
                    bottom: 0;
                    background: rgba(0, 0, 0, 0.8);
                    display: flex;
                    align-items: center;
                    justify-content: center;
                    z-index: 1000;
                }

                .modal {
                    background: #1a1a2e;
                    border: 1px solid #2a2a3e;
                    border-radius: 16px;
                    padding: 32px;
                    max-width: 500px;
                    width: 90%;
                }

                .modal h2 {
                    margin: 0 0 24px 0;
                    font-size: 24px;
                }

                .temp-password-display {
                    text-align: center;
                    padding: 20px;
                }

                .success-icon {
                    font-size: 64px;
                    margin-bottom: 16px;
                }

                .temp-password-display h3 {
                    margin: 0 0 24px 0;
                    color: #10b981;
                }

                .password-box {
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 12px;
                    padding: 20px;
                    margin-bottom: 16px;
                }

                .password-box label {
                    display: block;
                    margin-bottom: 12px;
                    color: #9ca3af;
                    font-size: 13px;
                }

                .password-value {
                    display: flex;
                    align-items: center;
                    gap: 12px;
                }

                .password-value code {
                    flex: 1;
                    background: #1a1a2e;
                    padding: 12px;
                    border-radius: 6px;
                    font-size: 16px;
                    color: #667eea;
                    font-family: 'Courier New', monospace;
                }

                .copy-btn {
                    padding: 8px 16px;
                    background: #667eea;
                    color: white;
                    border: none;
                    border-radius: 6px;
                    cursor: pointer;
                    font-weight: 500;
                }

                .warning {
                    color: #f59e0b;
                    font-size: 14px;
                    margin: 0;
                }

                .form-group {
                    margin-bottom: 20px;
                }

                .form-group label {
                    display: block;
                    margin-bottom: 8px;
                    font-weight: 500;
                }

                .form-group input,
                .form-group select {
                    width: 100%;
                    padding: 12px;
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 8px;
                    color: white;
                }

                .modal-actions {
                    display: flex;
                    gap: 12px;
                    justify-content: flex-end;
                    margin-top: 24px;
                }

                .cancel-btn {
                    padding: 12px 24px;
                    background: #374151;
                    color: white;
                    border: none;
                    border-radius: 8px;
                    font-weight: 600;
                    cursor: pointer;
                }

                .submit-btn {
                    padding: 12px 24px;
                    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                    color: white;
                    border: none;
                    border-radius: 8px;
                    font-weight: 600;
                    cursor: pointer;
                }
            `}</style>
        </div>
    );
};
