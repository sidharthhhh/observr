import React, { useState, useEffect } from 'react';
import { useSettingsStore, type Role, type Permission } from '../../stores/settingsStore';

export const RolesTab: React.FC = () => {
    const { roles, permissions, loading, fetchRoles, fetchPermissions, createRole, updateRole, deleteRole, updateRolePermissions } = useSettingsStore();
    const [showCreateModal, setShowCreateModal] = useState(false);
    const [selectedRole, setSelectedRole] = useState<Role | null>(null);
    const [showEditPermissionsModal, setShowEditPermissionsModal] = useState(false);

    useEffect(() => {
        fetchRoles();
        fetchPermissions();
    }, []);

    const handleCreateRole = async (e: React.FormEvent<HTMLFormElement>) => {
        e.preventDefault();
        const formData = new FormData(e.currentTarget);
        const name = formData.get('name') as string;
        const description = formData.get('description') as string;

        try {
            await createRole(name, description);
            setShowCreateModal(false);
            e.currentTarget.reset();
        } catch (error) {
            console.error('Failed to create role:', error);
        }
    };

    const handleDeleteRole = async (roleId: number, isSystem: boolean) => {
        if (isSystem) {
            alert('Cannot delete system roles');
            return;
        }
        if (confirm('Are you sure you want to delete this role?')) {
            try {
                await deleteRole(roleId);
            } catch (error) {
                console.error('Failed to delete role:', error);
            }
        }
    };

    const handleUpdatePermissions = async (roleId: number, permissionIds: number[]) => {
        try {
            await updateRolePermissions(roleId, permissionIds);
            setShowEditPermissionsModal(false);
            setSelectedRole(null);
        } catch (error) {
            console.error('Failed to update permissions:', error);
        }
    };

    return (
        <div className="roles-tab">
            <div className="tab-header">
                <h2>Roles</h2>
                <button className="btn-primary" onClick={() => setShowCreateModal(true)}>
                    Create Role
                </button>
            </div>

            {loading ? (
                <div className="loading">Loading roles...</div>
            ) : (
                <div className="roles-grid">
                    {roles.map((role) => (
                        <div key={role.id} className="role-card">
                            <div className="role-header">
                                <h3>{role.name}</h3>
                                {role.is_system && <span className="system-badge">System</span>}
                            </div>
                            <p className="role-description">{role.description}</p>
                            <div className="role-permissions">
                                <strong>Permissions:</strong>
                                <div className="permission-list">
                                    {role.permissions?.map((perm) => (
                                        <span key={perm.id} className="permission-badge">
                                            {perm.name}
                                        </span>
                                    )) || <span style={{ opacity: 0.5 }}>No permissions</span>}
                                </div>
                            </div>
                            <div className="role-actions">
                                <button
                                    className="btn-small"
                                    disabled={role.is_system}
                                    title={role.is_system ? "System roles cannot be modified" : "Edit permissions for this role"}
                                    onClick={() => {
                                        setSelectedRole(role);
                                        setShowEditPermissionsModal(true);
                                    }}
                                >
                                    Edit Permissions
                                </button>
                                {!role.is_system && (
                                    <button
                                        className="btn-small btn-danger"
                                        onClick={() => handleDeleteRole(role.id, role.is_system)}
                                    >
                                        Delete
                                    </button>
                                )}
                            </div>
                        </div>
                    ))}
                </div>
            )}

            {/* Create Role Modal */}
            {showCreateModal && (
                <div className="modal-overlay" onClick={() => setShowCreateModal(false)}>
                    <div className="modal-content" onClick={(e) => e.stopPropagation()}>
                        <h3>Create New Role</h3>
                        <form onSubmit={handleCreateRole}>
                            <div className="form-group">
                                <label>Role Name</label>
                                <input type="text" name="name" required placeholder="e.g., Developer" />
                            </div>
                            <div className="form-group">
                                <label>Description</label>
                                <textarea name="description" rows={3} placeholder="Describe this role..." />
                            </div>
                            <div className="modal-actions">
                                <button type="button" onClick={() => setShowCreateModal(false)}>
                                    Cancel
                                </button>
                                <button type="submit" className="btn-primary">
                                    Create
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            {/* Edit Permissions Modal */}
            {showEditPermissionsModal && selectedRole && (
                <div className="modal-overlay" onClick={() => setShowEditPermissionsModal(false)}>
                    <div className="modal-content" onClick={(e) => e.stopPropagation()}>
                        <h3>Edit Permissions for {selectedRole.name}</h3>
                        <form
                            onSubmit={(e) => {
                                e.preventDefault();
                                const formData = new FormData(e.currentTarget);
                                const permissionIds = Array.from(formData.getAll('permissions')).map(Number);
                                handleUpdatePermissions(selectedRole.id, permissionIds);
                            }}
                        >
                            <div className="form-group">
                                <div className="permissions-checkbox-group">
                                    {permissions.map((perm) => (
                                        <label key={perm.id} className="permission-checkbox-label">
                                            <input
                                                type="checkbox"
                                                name="permissions"
                                                value={perm.id}
                                                defaultChecked={selectedRole.permissions?.some((p) => p.id === perm.id)}
                                            />
                                            <div>
                                                <strong>{perm.name}</strong>
                                                {perm.tier && <span className="tier-badge">{perm.tier}</span>}
                                                <p>{perm.description}</p>
                                            </div>
                                        </label>
                                    ))}
                                </div>
                            </div>
                            <div className="modal-actions">
                                <button type="button" onClick={() => setShowEditPermissionsModal(false)}>
                                    Cancel
                                </button>
                                <button type="submit" className="btn-primary">
                                    Update Permissions
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            <style>{`
                .roles-tab {
                    padding: 20px;
                }

                .tab-header {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    margin-bottom: 20px;
                }

                .roles-grid {
                    display: grid;
                    grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
                    gap: 20px;
                }

                .role-card {
                    background: #1a1a2e;
                    padding: 20px;
                    border-radius: 12px;
                    border: 1px solid #2a2a3e;
                }

                .role-header {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    margin-bottom: 10px;
                }

                .role-header h3 {
                    margin: 0;
                    color: #fff;
                }

                .system-badge {
                    background: #6366f1;
                    color: white;
                    padding: 4px 12px;
                    border-radius: 12px;
                    font-size: 12px;
                    font-weight: 600;
                }

                .role-description {
                    color: #9ca3af;
                    margin-bottom: 15px;
                    font-size: 14px;
                }

                .role-permissions {
                    margin-bottom: 15px;
                }

                .role-permissions strong {
                    color: #fff;
                    display: block;
                    margin-bottom: 10px;
                    font-size: 14px;
                }

                .permission-list {
                    display: flex;
                    flex-wrap: wrap;
                    gap: 6px;
                }

                .permission-badge {
                    background: #374151;
                    color: #e5e7eb;
                    padding: 4px 10px;
                    border-radius: 12px;
                    font-size: 12px;
                }

                .role-actions {
                    display: flex;
                    gap: 10px;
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
                    padding: 8px 16px;
                    border: none;
                    border-radius: 6px;
                    cursor: pointer;
                    font-size: 14px;
                    font-weight: 500;
                }

                .btn-small:hover:not(:disabled) {
                    background: #4b5563;
                }

                .btn-small:disabled {
                    opacity: 0.5;
                    cursor: not-allowed;
                }

                .btn-danger {
                    background: #ef4444;
                }

                .btn-danger:hover {
                    background: #dc2626;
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
                    min-width: 500px;
                    max-width: 600px;
                    max-height: 80vh;
                    overflow-y: auto;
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
                .form-group textarea {
                    width: 100%;
                    padding: 10px;
                    background: #16213e;
                    border: 1px solid #2a2a3e;
                    border-radius: 6px;
                    color: #fff;
                    font-family: inherit;
                }

                .permissions-checkbox-group {
                    display: flex;
                    flex-direction: column;
                    gap: 12px;
                }

                .permission-checkbox-label {
                    display: flex;
                    gap: 12px;
                    padding: 12px;
                    background: #16213e;
                    border-radius: 6px;
                    cursor: pointer;
                    transition: background 0.2s;
                }

                .permission-checkbox-label:hover {
                    background: #1e2a4a;
                }

                .permission-checkbox-label input[type="checkbox"] {
                    width: 20px;
                    height: 20px;
                    cursor: pointer;
                    margin-top: 2px;
                }

                .permission-checkbox-label strong {
                    color: #fff;
                    font-size: 14px;
                    margin-bottom: 4px;
                    display: block;
                }

                .permission-checkbox-label p {
                    color: #9ca3af;
                    font-size: 13px;
                    margin: 0;
                }

                .tier-badge {
                    background: #f59e0b;
                    color: white;
                    padding: 2px 8px;
                    border-radius: 8px;
                    font-size: 11px;
                    margin-left: 8px;
                    font-weight: 600;
                }

                .modal-actions {
                    display: flex;
                    justify-content: flex-end;
                    gap: 10px;
                    margin-top: 24px;
                }

                .modal-actions button {
                    padding: 10px 24px;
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
            `}</style>
        </div>
    );
};
