import React, { useEffect, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { toast } from 'react-hot-toast';
import { Trash2, Bell, AlertTriangle } from 'lucide-react';
import { useUIStore } from '@/stores/uiStore';
import { useAuthStore } from '@/stores/authStore';

interface AlertRule {
    id: number;
    organization_id: number;
    name: string;
    query: string;
    threshold: number;
    duration: string;
    email: string;
    created_at: string;
}

export const AlertsView = () => {
    const { isDarkMode } = useUIStore();
    const { token, user } = useAuthStore();
    const [isCreating, setIsCreating] = useState(false);
    const queryClient = useQueryClient();

    const [name, setName] = useState('');
    const [conditionType, setConditionType] = useState('LATENCY_HIGH');
    const [threshold, setThreshold] = useState(100);
    const [duration, setDuration] = useState('5m');
    const [email, setEmail] = useState(user?.email || '');

    useEffect(() => {
        if (!email && user?.email) {
            setEmail(user.email);
        }
    }, [user?.email, email]);

    const { data: rules, isLoading } = useQuery<AlertRule[]>({
        queryKey: ['alertRules'],
        queryFn: async () => {
            const res = await fetch('/api/v1/alerts', {
                headers: {
                    Authorization: `Bearer ${token}`,
                },
            });
            if (!res.ok) throw new Error('Failed to fetch rules');
            const data = await res.json();
            return data || [];
        },
        enabled: !!token,
    });

    const createMutation = useMutation({
        mutationFn: async (newRule: Partial<AlertRule>) => {
            const res = await fetch('/api/v1/alerts', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                    Authorization: `Bearer ${token}`,
                },
                body: JSON.stringify(newRule),
            });
            if (!res.ok) throw new Error('Failed to create rule');
            return res.json();
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['alertRules'] });
            setIsCreating(false);
            toast.success('Alert rule created');
            resetForm();
        },
        onError: () => {
            toast.error('Failed to create alert rule');
        },
    });

    const deleteMutation = useMutation({
        mutationFn: async (id: number) => {
            const res = await fetch(`/api/v1/alerts/${id}`, {
                method: 'DELETE',
                headers: {
                    Authorization: `Bearer ${token}`,
                },
            });
            if (!res.ok) throw new Error('Failed to delete rule');
            return res.text();
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['alertRules'] });
            toast.success('Alert rule deleted');
        },
        onError: () => {
            toast.error('Failed to delete alert rule');
        },
    });

    const resetForm = () => {
        setName('');
        setConditionType('LATENCY_HIGH');
        setThreshold(100);
        setDuration('5m');
        setEmail(user?.email || '');
    };

    const handleCreate = () => {
        const targetEmail = email.trim() || user?.email || '';
        if (!targetEmail) {
            toast.error('Notification email is required');
            return;
        }
        createMutation.mutate({
            name: name.trim() || `${conditionType} Rule`,
            query: conditionType,
            threshold: Number(threshold),
            duration,
            email: targetEmail,
        });
    };

    const handleDelete = (id: number) => {
        if (confirm('Are you sure you want to delete this alert?')) {
            deleteMutation.mutate(id);
        }
    };

    return (
        <div className="p-6 space-y-6">
            <div className="flex justify-between items-center">
                <div>
                    <h1 className={`text-2xl font-bold ${isDarkMode ? 'text-white' : 'text-gray-900'}`}>
                        Alerts & Notifications
                    </h1>
                    <p className={`mt-1 ${isDarkMode ? 'text-gray-400' : 'text-gray-500'}`}>
                        Manage metric thresholds and email notifications for your organization.
                    </p>
                </div>
                <Button onClick={() => setIsCreating(!isCreating)}>
                    {isCreating ? 'Cancel' : 'New Alert Rule'}
                </Button>
            </div>

            {isCreating && (
                <Card className="p-6 border-l-4 border-l-primary animate-in fade-in slide-in-from-top-4">
                    <h3 className={`text-lg font-semibold mb-4 ${isDarkMode ? 'text-white' : 'text-gray-900'}`}>
                        Create New Alert Rule
                    </h3>
                    <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                        <div className="space-y-2">
                            <label className="text-sm font-medium">Rule Name</label>
                            <input
                                type="text"
                                className={`w-full p-2 rounded border ${isDarkMode ? 'bg-gray-800 border-gray-700' : 'bg-white border-gray-300'}`}
                                placeholder="e.g. Critical Latency"
                                value={name}
                                onChange={(e) => setName(e.target.value)}
                            />
                        </div>
                        <div className="space-y-2">
                            <label className="text-sm font-medium">Condition</label>
                            <select
                                className={`w-full p-2 rounded border ${isDarkMode ? 'bg-gray-800 border-gray-700' : 'bg-white border-gray-300'}`}
                                value={conditionType}
                                onChange={(e) => setConditionType(e.target.value)}
                            >
                                <option value="LATENCY_HIGH">API P95 Latency High (ms)</option>
                                <option value="REQUEST_LIMIT">Request Count Exceeded</option>
                                <option value="ERROR_RATE">Error Rate High (%)</option>
                            </select>
                        </div>
                        <div className="space-y-2">
                            <label className="text-sm font-medium">Threshold</label>
                            <input
                                type="number"
                                className={`w-full p-2 rounded border ${isDarkMode ? 'bg-gray-800 border-gray-700' : 'bg-white border-gray-300'}`}
                                value={threshold}
                                onChange={(e) => setThreshold(Number(e.target.value))}
                            />
                        </div>
                        <div className="space-y-2">
                            <label className="text-sm font-medium">Evaluation Window</label>
                            <select
                                className={`w-full p-2 rounded border ${isDarkMode ? 'bg-gray-800 border-gray-700' : 'bg-white border-gray-300'}`}
                                value={duration}
                                onChange={(e) => setDuration(e.target.value)}
                            >
                                <option value="1m">1 minute</option>
                                <option value="5m">5 minutes</option>
                                <option value="15m">15 minutes</option>
                                <option value="1h">1 hour</option>
                            </select>
                        </div>
                        <div className="space-y-2 md:col-span-2">
                            <label className="text-sm font-medium">Notification Email</label>
                            <input
                                type="email"
                                className={`w-full p-2 rounded border ${isDarkMode ? 'bg-gray-800 border-gray-700' : 'bg-white border-gray-300'}`}
                                placeholder="alerts@yourcompany.com"
                                value={email}
                                onChange={(e) => setEmail(e.target.value)}
                            />
                        </div>
                    </div>
                    <div className="mt-4 flex justify-end">
                        <Button onClick={handleCreate}>Create Rule</Button>
                    </div>
                </Card>
            )}

            <div className="grid gap-4">
                {isLoading ? (
                    <div className="text-center py-10 text-gray-500">Loading rules...</div>
                ) : rules?.length === 0 ? (
                    <div className={`text-center py-12 rounded-lg border-2 border-dashed ${isDarkMode ? 'border-gray-700 bg-gray-800/30' : 'border-gray-200 bg-gray-50'}`}>
                        <Bell className="mx-auto h-12 w-12 text-gray-400 mb-3" />
                        <h3 className={`text-lg font-medium ${isDarkMode ? 'text-white' : 'text-gray-900'}`}>No alerts configured</h3>
                        <p className="text-gray-500 mt-1">Create your first alert rule to get notified.</p>
                    </div>
                ) : (
                    rules?.map((rule) => (
                        <Card key={rule.id} className="p-4 flex justify-between items-center">
                            <div>
                                <h3 className={`font-semibold ${isDarkMode ? 'text-white' : 'text-gray-900'}`}>{rule.name}</h3>
                                <div className="flex items-center space-x-4 mt-2 text-sm text-gray-500">
                                    <span className="flex items-center">
                                        <AlertTriangle size={14} className="mr-1" />
                                        {rule.query} &gt; {rule.threshold}
                                    </span>
                                    <span>Window: {rule.duration}</span>
                                    <span>To: {rule.email}</span>
                                </div>
                            </div>
                            <Button
                                variant="ghost"
                                className="text-red-500 hover:text-red-600 hover:bg-red-500/10"
                                onClick={() => handleDelete(rule.id)}
                            >
                                <Trash2 size={18} />
                            </Button>
                        </Card>
                    ))
                )}
            </div>
        </div>
    );
};
