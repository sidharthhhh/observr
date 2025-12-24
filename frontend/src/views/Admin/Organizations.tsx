import React, { useEffect, useState } from 'react';
import { useAdminStore, type Organization } from '../../stores/adminStore';
import { toast } from 'react-hot-toast';

export const Organizations: React.FC = () => {
    const { organizations, loading, fetchOrganizations, createOrganization, updateOrganizationStatus, deleteOrganization } = useAdminStore();
    const [showCreateModal, setShowCreateModal] = useState(false);
    const [formData, setFormData] = useState({
        name: '',
        tier: 'basic',
        max_users: 50,
        website: '',
        description: '',
    });

    useEffect(() => {
        fetchOrganizations();
    }, []);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            await createOrganization(formData);
            toast.success('Organization created successfully');
            setShowCreateModal(false);
            setFormData({
                name: '',
                tier: 'basic',
                max_users: 50,
                website: '',
                description: '',
            });
        } catch (error) {
            toast.error('Failed to create organization');
        }
    };

    const handleStatusChange = async (id: number, status: string) => {
        try {
            await updateOrganizationStatus(id, status);
            toast.success(`Organization ${status}`);
        } catch (error) {
            toast.error('Failed to update status');
        }
    };

    return (
        <div className="organizations">
            <div className="page-header">
                <h1>Organizations</h1>
                <button onClick={() => setShowCreateModal(true)} className="create-btn">
                    + Create Organization
                </button>
            </div>

            {/* Organizations Table */}
            <div className="table-container">
                <table className="org-table">
                    <thead>
                        <tr>
                            <th>Organization</th>
                            <th>Tier</th>
                            <th>Users</th>
                            <th>Status</th>
                            <th>Created</th>
                            <th>Actions</th>
                        </tr>
                    </thead>
                    <tbody>
                        {organizations.map(org => (
                            <tr key={org.id}>
                                <td>
                                    <div className="org-cell">
                                        <div className="org-name">{org.name}</div>
                                        {org.website && <div className="org-website">{org.website}</div>}
                                    </div>
                                </td>
                                <td>
                                    <span className={`tier-badge ${org.tier}`}>
                                        {org.tier === 'premium' ? '✨ Premium' : '🚀 Basic'}
                                    </span>
                                </td>
                                <td>{org.user_count} / {org.max_users}</td>
                                <td>
                                    <span className={`status-badge ${org.status}`}>
                                        {org.status}
                                    </span>
                                </td>
                                <td>{new Date(org.created_at).toLocaleDateString()}</td>
                                <td>
                                    <div className="actions">
                                        {org.status === 'active' && (
                                            <button
                                                onClick={() => handleStatusChange(org.id, 'suspended')}
                                                className="action-btn suspend"
                                            >
                                                Suspend
                                            </button>
                                        )}
                                        {org.status === 'suspended' && (
                                            <button
                                                onClick={() => handleStatusChange(org.id, 'active')}
                                                className="action-btn activate"
                                            >
                                                Activate
                                            </button>
                                        )}
                                        <button
                                            onClick={() => {
                                                if (window.confirm('Are you sure you want to delete this organization? This action cannot be undone.')) {
                                                    deleteOrganization(org.id)
                                                        .then(() => toast.success('Organization deleted'))
                                                        .catch(() => toast.error('Failed to delete organization'));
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

            {/* Create Organization Modal */}
            {showCreateModal && (
                <div className="modal-overlay" onClick={() => setShowCreateModal(false)}>
                    <div className="modal" onClick={e => e.stopPropagation()}>
                        <h2>Create New Organization</h2>
                        <form onSubmit={handleCreate}>
                            <div className="form-group">
                                <label>Organization Name *</label>
                                <input
                                    type="text"
                                    value={formData.name}
                                    onChange={e => setFormData({ ...formData, name: e.target.value })}
                                    required
                                    placeholder="Acme Corp"
                                />
                            </div>

                            <div className="form-row">
                                <div className="form-group">
                                    <label>Tier *</label>
                                    <select
                                        value={formData.tier}
                                        onChange={e => setFormData({ ...formData, tier: e.target.value })}
                                    >
                                        <option value="basic">Basic</option>
                                        <option value="premium">Premium</option>
                                    </select>
                                </div>

                                <div className="form-group">
                                    <label>Max Users *</label>
                                    <input
                                        type="number"
                                        value={formData.max_users}
                                        onChange={e => setFormData({ ...formData, max_users: parseInt(e.target.value) })}
                                        min="1"
                                        required
                                    />
                                </div>
                            </div>

                            <div className="form-group">
                                <label>Website</label>
                                <input
                                    type="url"
                                    value={formData.website}
                                    onChange={e => setFormData({ ...formData, website: e.target.value })}
                                    placeholder="https://example.com"
                                />
                            </div>

                            <div className="form-group">
                                <label>Description</label>
                                <textarea
                                    value={formData.description}
                                    onChange={e => setFormData({ ...formData, description: e.target.value })}
                                    rows={3}
                                    placeholder="Brief description..."
                                />
                            </div>

                            <div className="modal-actions">
                                <button type="button" onClick={() => setShowCreateModal(false)} className="cancel-btn">
                                    Cancel
                                </button>
                                <button type="submit" className="submit-btn">
                                    Create Organization
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}

            <style>{`
                .organizations {
                    width: 100%;
                }

                .page-header {
                    display: flex;
                    justify-content: space-between;
                    align-items: center;
                    margin-bottom: 32px;
                }

                .page-header h1 {
                    margin: 0;
                    font-size: 32px;
                    font-weight: 700;
                }

                .create-btn {
                    background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
                    color: white;
                    border: none;
                    padding: 12px 24px;
                    border-radius: 8px;
                    font-weight: 600;
                    cursor: pointer;
                    transition: all 0.2s;
                    box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
                }

                .create-btn:hover {
                    transform: translateY(-2px);
                    box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
                }

                .table-container {
                    background: #1a1a2e;
                    border: 1px solid #2a2a3e;
                    border-radius: 16px;
                    overflow: hidden;
                }

                .org-table {
                    width: 100%;
                    border-collapse: collapse;
                }

                .org-table thead {
                    background: #0f0f1e;
                }

                .org-table th {
                    padding: 16px;
                    text-align: left;
                    font-weight: 600;
                    color: #9ca3af;
                    font-size: 13px;
                    text-transform: uppercase;
                    letter-spacing: 0.5px;
                }

                .org-table td {
                    padding: 16px;
                    border-top: 1px solid #2a2a3e;
                }

                .org-cell {
                    display: flex;
                    flex-direction: column;
                    gap: 4px;
                }

                .org-name {
                    font-weight: 600;
                    font-size: 15px;
                }

                .org-website {
                    font-size: 13px;
                    color: #667eea;
                }

                .tier-badge {
                    display: inline-block;
                    padding: 6px 12px;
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
                    display: inline-block;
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

                .action-btn.suspend {
                    background: rgba(239, 68, 68, 0.2);
                    color: #ef4444;
                }

                .action-btn.suspend:hover {
                    background: rgba(239, 68, 68, 0.3);
                }

                .action-btn.activate {
                    background: rgba(16, 185, 129, 0.2);
                    color: #10b981;
                }

                .action-btn.activate:hover {
                    background: rgba(16, 185, 129, 0.3);
                }

                .action-btn.delete {
                    background: rgba(239, 68, 68, 0.2);
                    color: #ef4444;
                }

                .action-btn.delete:hover {
                    background: rgba(239, 68, 68, 0.3);
                }

                /* Modal Styles */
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
                    max-width: 600px;
                    width: 90%;
                    max-height: 90vh;
                    overflow-y: auto;
                }

                .modal h2 {
                    margin: 0 0 24px 0;
                    font-size: 24px;
                    font-weight: 700;
                }

                .form-group {
                    margin-bottom: 20px;
                }

                .form-row {
                    display: grid;
                    grid-template-columns: 1fr 1fr;
                    gap: 16px;
                }

                .form-group label {
                    display: block;
                    margin-bottom: 8px;
                    font-weight: 500;
                    color: #e5e7eb;
                }

                .form-group input,
                .form-group select,
                .form-group textarea {
                    width: 100%;
                    padding: 12px;
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 8px;
                    color: white;
                    font-size: 14px;
                }

                .form-group input:focus,
                .form-group select:focus,
                .form-group textarea:focus {
                    outline: none;
                    border-color: #667eea;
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
