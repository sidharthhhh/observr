import { create } from 'zustand';

export interface Role {
    id: number;
    name: string;
    description: string;
    is_system: boolean;
    permissions?: Permission[];
}

export interface Permission {
    id: number;
    name: string;
    description: string;
    tier?: string;
}

export interface User {
    id: number;
    organization_id: number;
    email: string;
    full_name: string;
    is_active: boolean;
    created_at: string;
    updated_at: string;
    roles?: Role[];
}

interface SettingsState {
    // State
    users: User[];
    roles: Role[];
    permissions: Permission[];
    loading: boolean;
    error: string | null;

    // Actions
    fetchUsers: () => Promise<void>;
    fetchRoles: () => Promise<void>;
    fetchPermissions: () => Promise<void>;
    inviteUser: (email: string, fullName: string, roleIDs: number[]) => Promise<void>;
    updateUser: (id: number, fullName: string, isActive: boolean) => Promise<void>;
    updateUserRoles: (id: number, roleIDs: number[]) => Promise<void>;
    deleteUser: (id: number) => Promise<void>;
    createRole: (name: string, description: string) => Promise<void>;
    updateRole: (id: number, name: string, description: string) => Promise<void>;
    deleteRole: (id: number) => Promise<void>;
    updateRolePermissions: (id: number, permissionIDs: number[]) => Promise<void>;
}

const API_BASE = '/api/v1';

export const useSettingsStore = create<SettingsState>((set, get) => ({
    users: [],
    roles: [],
    permissions: [],
    loading: false,
    error: null,

    fetchUsers: async () => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/users`, {
                headers: {
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch users');

            const users = await response.json();
            set({ users, loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    fetchRoles: async () => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/roles`, {
                headers: {
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch roles');

            const roles = await response.json();
            set({ roles, loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    fetchPermissions: async () => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/permissions`, {
                headers: {
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to fetch permissions');

            const permissions = await response.json();
            set({ permissions, loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    inviteUser: async (email: string, fullName: string, roleIDs: number[]) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/users/invite`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({
                    email,
                    full_name: fullName,
                    role_ids: roleIDs,
                }),
            });

            if (!response.ok) throw new Error('Failed to invite user');

            await get().fetchUsers(); // Refresh users list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    updateUser: async (id: number, fullName: string, isActive: boolean) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/users/${id}`, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({
                    full_name: fullName,
                    is_active: isActive,
                }),
            });

            if (!response.ok) throw new Error('Failed to update user');

            await get().fetchUsers(); // Refresh users list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    updateUserRoles: async (id: number, roleIDs: number[]) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/users/${id}/roles`, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({
                    role_ids: roleIDs,
                }),
            });

            if (!response.ok) throw new Error('Failed to update user roles');

            await get().fetchUsers(); // Refresh users list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    deleteUser: async (id: number) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/users/${id}`, {
                method: 'DELETE',
                headers: {
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to delete user');

            await get().fetchUsers(); // Refresh users list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    createRole: async (name: string, description: string) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/roles`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({ name, description }),
            });

            if (!response.ok) throw new Error('Failed to create role');

            await get().fetchRoles(); // Refresh roles list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    updateRole: async (id: number, name: string, description: string) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/roles/${id}`, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({ name, description }),
            });

            if (!response.ok) throw new Error('Failed to update role');

            await get().fetchRoles(); // Refresh roles list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    deleteRole: async (id: number) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/roles/${id}`, {
                method: 'DELETE',
                headers: {
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
            });

            if (!response.ok) throw new Error('Failed to delete role');

            await get().fetchRoles(); // Refresh roles list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },

    updateRolePermissions: async (id: number, permissionIDs: number[]) => {
        set({ loading: true, error: null });
        try {
            const token = localStorage.getItem('auth-storage');
            const authData = token ? JSON.parse(token) : null;

            const response = await fetch(`${API_BASE}/roles/${id}/permissions`, {
                method: 'PUT',
                headers: {
                    'Content-Type': 'application/json',
                    'Authorization': `Bearer ${authData?.state?.token}`,
                },
                body: JSON.stringify({
                    permission_ids: permissionIDs,
                }),
            });

            if (!response.ok) throw new Error('Failed to update role permissions');

            await get().fetchRoles(); // Refresh roles list
            set({ loading: false });
        } catch (error) {
            set({ error: (error as Error).message, loading: false });
            throw error;
        }
    },
}));
