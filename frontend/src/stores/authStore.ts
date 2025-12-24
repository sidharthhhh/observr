import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface User {
    id: number;
    email: string;
    full_name: string;
    organization_id: number;
    is_platform_admin: boolean;
    roles?: {
        id: number;
        name: string;
        is_system: boolean;
        permissions?: {
            id: number;
            name: string;
            description: string;
            tier?: string;
        }[];
    }[];
}

interface Organization {
    id: number;
    name: string;
    tier: string;
    api_key?: string;
    logo_url?: string;
    brand_color?: string;
    website?: string;
    description?: string;
}

interface AuthState {
    user: User | null;
    organization: Organization | null;
    token: string | null;
    permissions: string[];

    // Actions
    login: (email: string, password: string) => Promise<void>;
    register: (data: RegisterData) => Promise<void>;
    logout: () => void;
    fetchProfile: () => Promise<void>;
    hasPermission: (permission: string) => boolean;
    hasTier: (tier: string) => boolean;
}

interface RegisterData {
    org_name: string;
    email: string;
    password: string;
    full_name: string;
    tier?: string;
}

export const useAuthStore = create<AuthState>()(
    persist(
        (set, get) => ({
            user: null,
            organization: null,
            token: null,
            permissions: [],

            login: async (email: string, password: string) => {
                try {
                    const response = await fetch('/api/v1/auth/login', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ email, password }),
                    });

                    if (!response.ok) {
                        throw new Error('Login failed');
                    }

                    const data = await response.json();

                    set({
                        user: data.user,
                        organization: data.user.organization,
                        token: data.token,
                        permissions: data.user.roles?.flatMap((r: any) =>
                            r.permissions?.map((p: any) => p.name) || []
                        ) || [],
                    });
                } catch (error) {
                    console.error('Login error:', error);
                    throw error;
                }
            },

            register: async (registerData: RegisterData) => {
                try {
                    const response = await fetch('/api/v1/auth/register', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify(registerData),
                    });

                    if (!response.ok) {
                        throw new Error('Registration failed');
                    }

                    const data = await response.json();

                    set({
                        user: data.user,
                        organization: data.user.organization,
                        token: data.token,
                        permissions: data.user.roles?.flatMap((r: any) =>
                            r.permissions?.map((p: any) => p.name) || []
                        ) || [],
                    });
                } catch (error) {
                    console.error('Registration error:', error);
                    throw error;
                }
            },

            fetchProfile: async () => {
                try {
                    const { token } = get();
                    if (!token) return;

                    const response = await fetch('/api/v1/profile', {
                        headers: {
                            'Authorization': `Bearer ${token}`,
                        },
                    });

                    if (!response.ok) {
                        throw new Error('Failed to fetch profile');
                    }

                    const user = await response.json();

                    set({
                        user: user,
                        organization: user.organization,
                        permissions: user.roles?.flatMap((r: any) =>
                            r.permissions?.map((p: any) => p.name) || []
                        ) || [],
                    });
                } catch (error) {
                    console.error('Fetch profile error:', error);
                }
            },

            logout: () => {
                set({
                    user: null,
                    organization: null,
                    token: null,
                    permissions: [],
                });
            },

            hasPermission: (permission: string) => {
                const { permissions } = get();
                return permissions.includes(permission);
            },

            hasTier: (tier: string) => {
                const { organization } = get();
                if (!organization) return false;

                if (tier === 'basic') return true; // Basic tier always accessible
                return organization.tier === tier;
            },
        }),
        {
            name: 'auth-storage',
        }

    )
);
