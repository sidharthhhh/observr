import { create } from 'zustand';
import { useAuthStore } from './authStore';

export interface Organization {
    id: number;
    name: string;
    tier: string;
    status: string;
    max_users: number;
    user_count: number;
    created_at: string;
    api_key?: string;
    logo_url?: string;
    brand_color?: string;
    website?: string;
    description?: string;
}

export interface OrganizationResource {
    id: number;
    organization_id: number;
    resource_type: string;
    usage_count: number;
    last_updated: string;
}

export interface OrganizationFeature {
    id: number;
    organization_id: number;
    feature_name: string;
    enabled: boolean;
    enabled_at?: string;
}

export interface AdminUser {
    id: number;
    email: string;
    full_name: string;
    organization_id: number;
    is_active: boolean;
    created_at: string;
    organization?: {
        name: string;
    };
    roles?: Array<{
        id: number;
        name: string;
    }>;
}

interface AdminState {
    // Organizations
    organizations: Organization[];
    selectedOrganization: Organization | null;
    organizationResources: OrganizationResource[];
    organizationFeatures: OrganizationFeature[];

    // Users
    users: AdminUser[];
    selectedUser: AdminUser | null;

    // UI State
    loading: boolean;
    error: string | null;

    // Actions - Organizations
    fetchOrganizations: () => Promise<void>;
    createOrganization: (data: any) => Promise<void>;
    updateOrganizationStatus: (id: number, status: string) => Promise<void>;
    fetchOrganizationResources: (id: number) => Promise<void>;
    fetchOrganizationFeatures: (id: number) => Promise<void>;
    toggleOrganizationFeature: (orgId: number, featureName: string, enabled: boolean) => Promise<void>;
    updateOrganization: (id: number, data: any) => Promise<void>;

    deleteOrganization: (id: number) => Promise<void>;

    // Actions - Users
    fetchAllUsers: () => Promise<void>;
    createUser: (data: any) => Promise<{ user: AdminUser; temp_password: string }>;
    updateUserRoles: (userId: number, roleIds: number[]) => Promise<void>;
    toggleUserStatus: (userId: number, isActive: boolean) => Promise<void>;
    makeUserAdmin: (userId: number, isSuperAdmin: boolean) => Promise<void>;
    makeOrgAdmin: (userId: number) => Promise<void>;
    removeOrgAdmin: (userId: number) => Promise<void>;
    removeUserAdmin: (userId: number) => Promise<void>;
    resetUserPassword: (userId: number, password: string) => Promise<void>;
    deleteUser: (id: number) => Promise<void>;

    // Utility
    setSelectedOrganization: (org: Organization | null) => void;
    setSelectedUser: (user: AdminUser | null) => void;
}

const API_BASE = '/api/v1/admin/platform';

export const useAdminStore = create<AdminState>((set, get) => ({
    // Initial state
    organizations: [],
    selectedOrganization: null,
    organizationResources: [],
    organizationFeatures: [],
    users: [],
    selectedUser: null,
    loading: false,
    error: null,

    // Organizations Actions
    fetchOrganizations: async () => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations`, {
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch organizations');

            const data = await response.json();
            set({ organizations: data, loading: false });
        } catch (error: any) {
            set({ error: error.message, loading: false });
        }
    },

    createOrganization: async (data) => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(data),
            });

            if (!response.ok) throw new Error('Failed to create organization');

            await get().fetchOrganizations();
        } catch (error: any) {
            set({ error: error.message, loading: false });
            throw error;
        }
    },

    updateOrganizationStatus: async (id, status) => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations/${id}/status`, {
                method: 'PUT',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ status }),
            });

            if (!response.ok) throw new Error('Failed to update organization status');

            await get().fetchOrganizations();
        } catch (error: any) {
            set({ error: error.message, loading: false });
            throw error;
        }
    },

    fetchOrganizationResources: async (id) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations/${id}/resources`, {
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch resources');

            const data = await response.json();
            set({ organizationResources: data });
        } catch (error: any) {
            set({ error: error.message });
        }
    },

    fetchOrganizationFeatures: async (id) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations/${id}/features`, {
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch features');

            const data = await response.json();
            set({ organizationFeatures: data });
        } catch (error: any) {
            set({ error: error.message });
        }
    },

    toggleOrganizationFeature: async (orgId, featureName, enabled) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations/${orgId}/features`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ feature_name: featureName, enabled }),
            });

            if (!response.ok) throw new Error('Failed to toggle feature');

            await get().fetchOrganizationFeatures(orgId);
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    deleteOrganization: async (id: number) => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations/${id}`, {
                method: 'DELETE',
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to delete organization');

            await get().fetchOrganizations();
        } catch (error: any) {
            set({ error: error.message, loading: false });
            throw error;
        }
    },

    // Users Actions
    fetchAllUsers: async () => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users`, {
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch users');

            const data = await response.json();
            set({ users: data, loading: false });
        } catch (error: any) {
            set({ error: error.message, loading: false });
        }
    },

    createUser: async (data) => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(data),
            });

            if (!response.ok) throw new Error('Failed to create user');

            const result = await response.json();
            await get().fetchAllUsers();
            set({ loading: false });
            return result;
        } catch (error: any) {
            set({ error: error.message, loading: false });
            throw error;
        }
    },

    deleteUser: async (id: number) => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${id}`, {
                method: 'DELETE',
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to delete user');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message, loading: false });
            throw error;
        }
    },

    updateUserRoles: async (userId, roleIds) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/roles`, {
                method: 'PUT',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ role_ids: roleIds }),
            });

            if (!response.ok) throw new Error('Failed to update user roles');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    toggleUserStatus: async (userId, isActive) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/status`, {
                method: 'PUT',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ is_active: isActive }),
            });

            if (!response.ok) throw new Error('Failed to update user status');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    makeUserAdmin: async (userId, isSuperAdmin) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/make-admin`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ is_super_admin: isSuperAdmin }),
            });

            if (!response.ok) throw new Error('Failed to make user admin');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    makeOrgAdmin: async (userId) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/make-org-admin`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to make user org admin');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    removeOrgAdmin: async (userId) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/remove-org-admin`, {
                method: 'POST',
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to remove org admin');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    removeUserAdmin: async (userId) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/remove-admin`, {
                method: 'DELETE',
                headers: {
                    'Authorization': `Bearer ${token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to remove admin');

            await get().fetchAllUsers();
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    updateOrganization: async (id, data) => {
        set({ loading: true, error: null });
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/organizations/${id}`, {
                method: 'PUT',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify(data),
            });

            if (!response.ok) throw new Error('Failed to update organization');

            await get().fetchOrganizations();
        } catch (error: any) {
            set({ error: error.message, loading: false });
            throw error;
        }
    },

    resetUserPassword: async (userId, password) => {
        try {
            const token = useAuthStore.getState().token;
            const response = await fetch(`${API_BASE}/users/${userId}/password`, {
                method: 'PUT',
                headers: {
                    'Authorization': `Bearer ${token}`,
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ password }),
            });

            if (!response.ok) throw new Error('Failed to reset password');
        } catch (error: any) {
            set({ error: error.message });
            throw error;
        }
    },

    // Utility
    setSelectedOrganization: (org) => set({ selectedOrganization: org }),
    setSelectedUser: (user) => set({ selectedUser: user }),
}));
