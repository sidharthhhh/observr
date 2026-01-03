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
        <div className="max-w-4xl">
            <div className="bg-white dark:bg-[#1a1a2e] border border-gray-200 dark:border-[#2a2a3e] rounded-xl p-8 mb-8">
                <div className="mb-8">
                    <h3 className="text-xl font-semibold mb-2 text-gray-900 dark:text-white">Organization Profile</h3>
                    <p className="text-gray-500 dark:text-[#9ca3af] text-sm m-0">Manage your organization's public profile and branding</p>
                </div>

                <form onSubmit={handleSubmit}>
                    <div className="mb-6">
                        <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Organization Name</label>
                        <input
                            type="text"
                            value={formData.name}
                            onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                            placeholder="Acme Corp"
                            className="w-full px-4 py-2.5 bg-gray-50 dark:bg-[#0f0f1e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:outline-none focus:border-primary transition-colors"
                        />
                    </div>

                    <div className="mb-6">
                        <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Website</label>
                        <input
                            type="url"
                            value={formData.website}
                            onChange={(e) => setFormData({ ...formData, website: e.target.value })}
                            placeholder="https://acme.com"
                            className="w-full px-4 py-2.5 bg-gray-50 dark:bg-[#0f0f1e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:outline-none focus:border-primary transition-colors"
                        />
                    </div>

                    <div className="mb-6">
                        <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Description</label>
                        <textarea
                            value={formData.description}
                            onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                            placeholder="Tell us about your organization..."
                            className="w-full px-4 py-2.5 bg-gray-50 dark:bg-[#0f0f1e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:outline-none focus:border-primary transition-colors resize-y min-h-[100px]"
                            rows={4}
                        />
                    </div>

                    <div className="h-px bg-gray-200 dark:bg-[#2a2a3e] my-8"></div>

                    <div className="mb-8">
                        <h3 className="text-lg font-semibold mb-5 text-gray-900 dark:text-white">Organization Details</h3>

                        <div className="grid grid-cols-1 md:grid-cols-2 gap-5">
                            <div>
                                <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Tier</label>
                                <div className="inline-flex items-center gap-1.5 px-4 py-2 bg-gradient-to-r from-blue-500 to-violet-500 text-white rounded-full text-sm font-semibold">
                                    {organization?.tier === 'premium' ? '✨ Premium' : '🚀 Basic'}
                                </div>
                            </div>

                            <div>
                                <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">API Key</label>
                                <div className="flex items-center gap-2.5 p-2.5 bg-gray-50 dark:bg-[#0f0f1e] border border-gray-300 dark:border-[#2a2a3e] rounded-md">
                                    <code className="flex-1 font-mono text-emerald-600 dark:text-emerald-500 text-sm overflow-hidden text-ellipsis">
                                        {organization?.api_key || '••••••••••••••'}
                                    </code>
                                    {organization?.api_key && (
                                        <button
                                            type="button"
                                            onClick={() => {
                                                navigator.clipboard.writeText(organization.api_key!);
                                                toast.success('API key copied to clipboard');
                                            }}
                                            className="px-3 py-1 bg-gray-200 dark:bg-[#374151] hover:bg-gray-300 dark:hover:bg-[#4b5563] text-gray-800 dark:text-white border-0 rounded text-xs cursor-pointer transition-colors"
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
                                            className="px-3 py-1 bg-red-500 hover:bg-red-600 text-white border-0 rounded text-xs cursor-pointer transition-colors"
                                        >
                                            Regenerate
                                        </button>
                                    )}
                                </div>
                            </div>
                        </div>
                    </div>

                    <div className="h-px bg-gray-200 dark:bg-[#2a2a3e] my-8"></div>

                    <div className="mb-8">
                        <h3 className="text-lg font-semibold mb-2 text-gray-900 dark:text-white">Branding</h3>
                        <p className="text-gray-500 dark:text-[#9ca3af] text-sm mb-5">Customize how your dashboard looks</p>

                        <div className="flex gap-5 items-start">
                            <div className="flex-1">
                                <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Logo URL</label>
                                <input
                                    type="text"
                                    value={formData.logo_url}
                                    onChange={(e) => setFormData({ ...formData, logo_url: e.target.value })}
                                    placeholder="https://..."
                                    className="w-full px-4 py-2.5 bg-gray-50 dark:bg-[#0f0f1e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:outline-none focus:border-primary transition-colors"
                                />
                                <small className="block mt-1.5 text-gray-500 text-xs">Enter a URL for your company logo (PNG or SVG recommended)</small>
                            </div>

                            <div>
                                <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Brand Color</label>
                                <div className="flex items-center gap-2.5">
                                    <input
                                        type="color"
                                        value={formData.brand_color}
                                        onChange={(e) => setFormData({ ...formData, brand_color: e.target.value })}
                                        className="w-10 h-10 p-0 border-0 rounded cursor-pointer bg-transparent"
                                    />
                                    <input
                                        type="text"
                                        value={formData.brand_color}
                                        onChange={(e) => setFormData({ ...formData, brand_color: e.target.value })}
                                        className="w-24 px-4 py-2.5 bg-gray-50 dark:bg-[#0f0f1e] border border-gray-300 dark:border-[#2a2a3e] rounded-md text-gray-900 dark:text-white text-sm focus:outline-none focus:border-primary transition-colors"
                                    />
                                </div>
                            </div>
                        </div>

                        {formData.logo_url && (
                            <div className="mt-5">
                                <label className="block mb-2 text-sm font-medium text-gray-700 dark:text-[#e5e7eb]">Preview</label>
                                <div
                                    className="w-32 h-16 border-2 border-dashed border-gray-300 dark:border-[#2a2a3e] rounded-lg flex items-center justify-center bg-gray-50 dark:bg-[#0f0f1e] p-2"
                                    style={{ borderColor: formData.brand_color }}
                                >
                                    <img
                                        src={formData.logo_url}
                                        alt="Logo Preview"
                                        className="max-w-full max-h-full object-contain"
                                        onError={(e) => (e.currentTarget.style.display = 'none')}
                                    />
                                </div>
                            </div>
                        )}
                    </div>

                    <div className="mt-10 flex justify-end">
                        <button
                            type="submit"
                            disabled={loading}
                            className="bg-primary hover:bg-blue-600 disabled:opacity-70 disabled:cursor-not-allowed text-white border-0 px-8 py-3 rounded-md font-medium cursor-pointer transition-colors"
                        >
                            {loading ? 'Saving...' : 'Save Changes'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
};
