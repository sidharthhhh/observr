import React, { useEffect, useState } from 'react';
import { useSettingsStore } from '../../stores/settingsStore';
import { toast } from 'react-hot-toast';

export const OrganizationTab: React.FC = () => {
    const { organization, fetchOrganization, updateOrganization, regenerateAPIKey, loading } = useSettingsStore();

    const [formData, setFormData] = useState({
        name: '',
        website: '',
        description: '',
        logo_url: '',
        brand_color: '#3b82f6',
    });

    useEffect(() => {
        fetchOrganization();
    }, []);

    useEffect(() => {
        if (organization) {
            setFormData({
                name: organization.name || '',
                website: organization.website || '',
                description: organization.description || '',
                logo_url: organization.logo_url || '',
                brand_color: organization.brand_color || '#3b82f6',
            });
        }
    }, [organization]);

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        try {
            await updateOrganization(formData);
            toast.success('Organization settings updated');
        } catch (error) {
            toast.error('Failed to update settings');
            console.error(error);
        }
    };

    return (
        <div className="org-settings">
            <div className="card">
                <div className="card-header">
                    <h3>Organization Profile</h3>
                    <p>Manage your organization's public profile and branding</p>
                </div>

                <form onSubmit={handleSubmit} className="org-form">
                    <div className="form-group">
                        <label>Organization Name</label>
                        <input
                            type="text"
                            value={formData.name}
                            onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                            placeholder="Acme Corp"
                            className="input-field"
                        />
                    </div>

                    <div className="form-group">
                        <label>Website</label>
                        <input
                            type="url"
                            value={formData.website}
                            onChange={(e) => setFormData({ ...formData, website: e.target.value })}
                            placeholder="https://acme.com"
                            className="input-field"
                        />
                    </div>

                    <div className="form-group">
                        <label>Description</label>
                        <textarea
                            value={formData.description}
                            onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                            placeholder="Tell us about your organization..."
                            className="input-field textarea"
                            rows={4}
                        />
                    </div>

                    <div className="divider"></div>

                    <div className="info-section">
                        <h3>Organization Details</h3>

                        <div className="info-grid">
                            <div className="info-item">
                                <label>Tier</label>
                                <div className="tier-badge">
                                    {organization?.tier === 'premium' ? '✨ Premium' : '🚀 Basic'}
                                </div>
                            </div>

                            <div className="info-item">
                                <label>API Key</label>
                                <div className="api-key-display">
                                    <code>{organization?.api_key || '••••••••••••••'}</code>
                                    {organization?.api_key && (
                                        <button
                                            type="button"
                                            onClick={() => {
                                                navigator.clipboard.writeText(organization.api_key!);
                                                toast.success('API key copied to clipboard');
                                            }}
                                            className="copy-btn"
                                        >
                                            Copy
                                        </button>
                                    )}
                                    {organization?.api_key && (
                                        <button
                                            type="button"
                                            onClick={async () => {
                                                if (window.confirm('Are you sure? This will invalidate the existing API key immediately.')) {
                                                    try {
                                                        await regenerateAPIKey();
                                                        toast.success('API Key regenerated');
                                                    } catch (error) {
                                                        toast.error('Failed to regenerate key');
                                                    }
                                                }
                                            }}
                                            className="regenerate-btn"
                                        >
                                            Regenerate
                                        </button>
                                    )}
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="divider"></div>

                    <div className="branding-section">
                        <h3>Branding</h3>
                        <p>Customize how your dashboard looks</p>

                        <div className="form-row">
                            <div className="form-group flex-1">
                                <label>Logo URL</label>
                                <input
                                    type="text"
                                    value={formData.logo_url}
                                    onChange={(e) => setFormData({ ...formData, logo_url: e.target.value })}
                                    placeholder="https://..."
                                    className="input-field"
                                />
                                <small>Enter a URL for your company logo (PNG or SVG recommended)</small>
                            </div>

                            <div className="form-group">
                                <label>Brand Color</label>
                                <div className="color-picker-wrapper">
                                    <input
                                        type="color"
                                        value={formData.brand_color}
                                        onChange={(e) => setFormData({ ...formData, brand_color: e.target.value })}
                                        className="color-input"
                                    />
                                    <input
                                        type="text"
                                        value={formData.brand_color}
                                        onChange={(e) => setFormData({ ...formData, brand_color: e.target.value })}
                                        className="input-field color-text"
                                    />
                                </div>
                            </div>
                        </div>

                        {formData.logo_url && (
                            <div className="preview-box">
                                <label>Preview</label>
                                <div className="logo-preview" style={{ borderColor: formData.brand_color }}>
                                    <img src={formData.logo_url} alt="Logo Preview" onError={(e) => (e.currentTarget.style.display = 'none')} />
                                </div>
                            </div>
                        )}
                    </div>

                    <div className="form-actions">
                        <button type="submit" className="save-button" disabled={loading}>
                            {loading ? 'Saving...' : 'Save Changes'}
                        </button>
                    </div>
                </form>
            </div>

            <style>{`
                .org-settings {
                    max-width: 800px;
                }

                .card {
                    background: #1a1a2e;
                    border: 1px solid #2a2a3e;
                    border-radius: 12px;
                    padding: 30px;
                }

                .card-header {
                    margin-bottom: 30px;
                }

                .card-header h3 {
                    margin: 0 0 8px 0;
                    font-size: 20px;
                    font-weight: 600;
                }

                .card-header p {
                    margin: 0;
                    color: #9ca3af;
                    font-size: 14px;
                }

                .form-group {
                    margin-bottom: 24px;
                }

                .form-group label {
                    display: block;
                    margin-bottom: 8px;
                    color: #e5e7eb;
                    font-size: 14px;
                    font-weight: 500;
                }

                .input-field {
                    width: 100%;
                    padding: 10px 14px;
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 6px;
                    color: #fff;
                    font-size: 14px;
                    transition: border-color 0.2s;
                }

                .input-field:focus {
                    outline: none;
                    border-color: #3b82f6;
                }

                .textarea {
                    resize: vertical;
                }

                .divider {
                    height: 1px;
                    background: #2a2a3e;
                    margin: 30px 0;
                }

                .branding-section h3 {
                    font-size: 18px;
                    margin: 0 0 8px 0;
                }

                .branding-section p {
                    color: #9ca3af;
                    margin: 0 0 20px 0;
                    font-size: 14px;
                }

                .form-row {
                    display: flex;
                    gap: 20px;
                    align-items: flex-start;
                }

                .flex-1 {
                    flex: 1;
                }

                .color-picker-wrapper {
                    display: flex;
                    align-items: center;
                    gap: 10px;
                }

                .color-input {
                    width: 40px;
                    height: 40px;
                    padding: 0;
                    border: none;
                    border-radius: 4px;
                    cursor: pointer;
                    background: none;
                }

                .color-text {
                    width: 100px;
                }

                .logo-preview {
                    width: 120px;
                    height: 60px;
                    border: 2px dashed #2a2a3e;
                    border-radius: 8px;
                    display: flex;
                    align-items: center;
                    justify-content: center;
                    background: #0f0f1e;
                    padding: 10px;
                }

                .logo-preview img {
                    max-width: 100%;
                    max-height: 100%;
                    object-fit: contain;
                }

                .form-actions {
                    margin-top: 40px;
                    display: flex;
                    justify-content: flex-end;
                }

                .save-button {
                    background: #3b82f6;
                    color: white;
                    border: none;
                    padding: 12px 30px;
                    border-radius: 6px;
                    font-weight: 500;
                    cursor: pointer;
                    transition: background 0.2s;
                }

                .save-button:hover:not(:disabled) {
                    background: #2563eb;
                }

                .save-button:disabled {
                    opacity: 0.7;
                    cursor: not-allowed;
                }

                small {
                    display: block;
                    margin-top: 6px;
                    color: #6b7280;
                    font-size: 12px;
                }

                .info-section h3 {
                    font-size: 18px;
                    margin: 0 0 20px 0;
                }

                .info-grid {
                    display: grid;
                    grid-template-columns: repeat(2, 1fr);
                    gap: 20px;
                }

                .info-item label {
                    display: block;
                    margin-bottom: 8px;
                    color: #e5e7eb;
                    font-size: 14px;
                    font-weight: 500;
                }

                .tier-badge {
                    display: inline-flex;
                    align-items: center;
                    gap: 6px;
                    padding: 8px 16px;
                    background: linear-gradient(135deg, #3b82f6 0%, #8b5cf6 100%);
                    color: white;
                    border-radius: 20px;
                    font-weight: 600;
                    font-size: 14px;
                }

                .api-key-display {
                    display: flex;
                    align-items: center;
                    gap: 10px;
                    padding: 10px 14px;
                    background: #0f0f1e;
                    border: 1px solid #2a2a3e;
                    border-radius: 6px;
                }

                .api-key-display code {
                    flex: 1;
                    font-family: 'Courier New', monospace;
                    color: #10b981;
                    font-size: 13px;
                    overflow: hidden;
                    text-overflow: ellipsis;
                }

                .copy-btn {
                    background: #374151;
                    color: white;
                    border: none;
                    padding: 4px 12px;
                    border-radius: 4px;
                    font-size: 12px;
                    cursor: pointer;
                    transition: background 0.2s;
                }

                .copy-btn:hover {
                    background: #4b5563;
                }

                .regenerate-btn {
                    background: #ef4444;
                    color: white;
                    border: none;
                    padding: 4px 12px;
                    border-radius: 4px;
                    font-size: 12px;
                    cursor: pointer;
                    transition: background 0.2s;
                }

                .regenerate-btn:hover {
                    background: #dc2626;
                }
            `}</style>
        </div>
    );
};
