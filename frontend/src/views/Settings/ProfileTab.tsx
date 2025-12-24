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
                const error = await response.json();
                throw new Error(error.error || 'Failed to update password');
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
        <div className="profile-tab">
            <div className="profile-section">
                <div className="section-header">
                    <h2>My Profile</h2>
                    {organization?.logo_url && (
                        <div className="org-logo">
                            <img src={organization.logo_url} alt={organization.name} />
                        </div>
                    )}
                </div>
                <div className="profile-details">
                    <div className="detail-item">
                        <label>Full Name</label>
                        <div className="value">{user?.full_name}</div>
                    </div>
                    <div className="detail-item">
                        <label>Email Address</label>
                        <div className="value">{user?.email}</div>
                    </div>
                    <div className="detail-item">
                        <label>Organization</label>
                        <div className="value">{organization?.name}</div>
                    </div>
                    <div className="detail-item">
                        <label>Roles</label>
                        <div className="roles-list">
                            {user?.roles && user.roles.length > 0 ? (
                                user.roles.map(role => (
                                    <span key={role.id} className={`role-badge ${role.is_system ? 'system' : 'custom'}`}>
                                        {role.is_system && <span className="badge-icon">🔒</span>}
                                        {role.name}
                                    </span>
                                ))
                            ) : (
                                <span className="no-roles">No roles assigned</span>
                            )}
                        </div>
                    </div>

                    <div className="detail-item full-width">
                        <label>Permissions</label>
                        <div className="permissions-grid">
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
                                        return <span className="no-roles">No permissions granted</span>;
                                    }

                                    // Group by category
                                    const monitoring = permArray.filter(p => p.name.includes('view_'));
                                    const management = permArray.filter(p => p.name.includes('manage_'));

                                    return (
                                        <>
                                            {monitoring.length > 0 && (
                                                <div className="perm-category">
                                                    <h4>👁️ Monitoring</h4>
                                                    <div className="perm-list">
                                                        {monitoring.map(perm => (
                                                            <span key={perm.id} className="perm-badge">
                                                                {perm.name}
                                                                {perm.tier === 'premium' && <span className="tier-tag">✨</span>}
                                                            </span>
                                                        ))}
                                                    </div>
                                                </div>
                                            )}
                                            {management.length > 0 && (
                                                <div className="perm-category">
                                                    <h4>⚙️ Management</h4>
                                                    <div className="perm-list">
                                                        {management.map(perm => (
                                                            <span key={perm.id} className="perm-badge">
                                                                {perm.name}
                                                                {perm.tier === 'premium' && <span className="tier-tag">✨</span>}
                                                            </span>
                                                        ))}
                                                    </div>
                                                </div>
                                            )}
                                        </>
                                    );
                                })()
                            ) : (
                                <span className="no-roles">No permissions - contact your admin</span>
                            )}
                        </div>
                    </div>
                </div>
            </div>

            <div className="profile-section">
                <h2>Change Password</h2>
                <form onSubmit={handleChangePassword} className="password-form">
                    <div className="form-group">
                        <label>Current Password</label>
                        <input type="password" name="currentPassword" required />
                    </div>
                    <div className="form-group">
                        <label>New Password</label>
                        <input type="password" name="newPassword" required />
                    </div>
                    <div className="form-group">
                        <label>Confirm New Password</label>
                        <input type="password" name="confirmPassword" required />
                    </div>
                    <div className="form-actions">
                        <button type="submit" className="btn-primary" disabled={loading}>
                            {loading ? 'Updating...' : 'Update Password'}
                        </button>
                    </div>
                </form>
            </div>

            <style>{`
                .profile-tab {
                    padding: 20px 0;
                    max-width: 800px;
                }

                .profile-section {
                    background: #1a1a2e;
                    border-radius: 8px;
                    padding: 30px;
                    margin-bottom: 30px;
                }

                .section-header {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    border-bottom: 1px solid #2a2a3e;
                    padding-bottom: 15px;
                    margin-bottom: 25px;
                }

                .profile-section h2 {
                    margin: 0;
                    font-size: 20px;
                    color: #fff;
                }

                .org-logo img {
                    height: 40px;
                    width: auto;
                    object-fit: contain;
                }

                .profile-details {
                    display: grid;
                    grid-template-columns: repeat(2, 1fr);
                    gap: 30px;
                }

                .profile-details .full-width {
                    grid-column: 1 / -1;
                }

                .detail-item label {
                    display: block;
                    color: #9ca3af;
                    font-size: 14px;
                    margin-bottom: 8px;
                }

                .detail-item .value {
                    color: #fff;
                    font-size: 16px;
                    font-weight: 500;
                }

                .roles-list {
                    display: flex;
                    gap: 8px;
                    flex-wrap: wrap;
                }

                .role-badge {
                    background: #3b82f6;
                    color: white;
                    padding: 4px 10px;
                    border-radius: 12px;
                    font-size: 12px;
                    font-weight: 500;
                    display: inline-flex;
                    align-items: center;
                    gap: 4px;
                }

                .role-badge.system {
                    background: #6366f1;
                }

                .role-badge.custom {
                    background: #10b981;
                }

                .badge-icon {
                    font-size: 10px;
                }

                .no-roles {
                    color: #9ca3af;
                    font-style: italic;
                }

                .permissions-grid {
                    display: flex;
                    flex-direction: column;
                    gap: 20px;
                }

                .perm-category h4 {
                    margin: 0 0 12px 0;
                    color: #e5e7eb;
                    font-size: 14px;
                    font-weight: 600;
                }

                .perm-list {
                    display: flex;
                    flex-wrap: wrap;
                    gap: 8px;
                }

                .perm-badge {
                    background: #374151;
                    color: #e5e7eb;
                    padding: 6px 12px;
                    border-radius: 12px;
                    font-size: 12px;
                    font-weight: 500;
                    display: inline-flex;
                    align-items: center;
                    gap: 4px;
                }

                .tier-tag {
                    font-size: 10px;
                }

                .password-form {
                    max-width: 400px;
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

                .form-group input {
                    width: 100%;
                    padding: 10px;
                    background: #16213e;
                    border: 1px solid #2a2a3e;
                    border-radius: 6px;
                    color: #fff;
                    font-size: 14px;
                }

                .form-group input:focus {
                    border-color: #3b82f6;
                    outline: none;
                }

                .btn-primary {
                    background: #3b82f6;
                    color: white;
                    padding: 10px 20px;
                    border: none;
                    border-radius: 6px;
                    cursor: pointer;
                    font-weight: 500;
                    font-size: 14px;
                }

                .btn-primary:hover {
                    background: #2563eb;
                }

                .btn-primary:disabled {
                    opacity: 0.7;
                    cursor: not-allowed;
                }
            `}</style>
        </div>
    );
};
