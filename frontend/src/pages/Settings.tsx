import { useEffect, useState } from 'react';
import {
    HiOutlineEnvelope,
    HiOutlineChatBubbleLeftRight,
    HiOutlinePlusCircle,
    HiOutlineXMark,
} from 'react-icons/hi2';
import { getNotificationRules, createNotificationRule } from '../services/api';
import type { AlertRule, EmailConfig, LineConfig } from '../interfaces/types';
import { useAuthStore } from '../stateManage/authStore';
import { formatDate } from '../utils/formatters';

export default function Settings() {
    const user = useAuthStore((s) => s.user);
    const [rules, setRules] = useState<AlertRule[]>([]);
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);

    const fetchRules = () => {
        setLoading(true);
        getNotificationRules()
            .then((res) => setRules(res.rules ?? []))
            .catch(() => { })
            .finally(() => setLoading(false));
    };

    useEffect(() => {
        fetchRules();
    }, []);

    return (
        <div className="space-y-6 max-w-4xl">
            <h1 className="text-2xl font-bold text-white">Settings</h1>

            {/* User Info */}
            <div className="bg-surface border border-slate-700/50 rounded-2xl p-6">
                <h3 className="text-lg font-semibold text-white mb-4">User Information</h3>
                <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 text-sm">
                    <div>
                        <p className="text-slate-500 mb-1">Username</p>
                        <p className="text-slate-200 font-medium">{user?.username ?? '—'}</p>
                    </div>
                    <div>
                        <p className="text-slate-500 mb-1">Role</p>
                        <span className={`inline-block px-3 py-1 rounded-full text-xs font-semibold capitalize
              ${user?.role === 'admin'
                                ? 'bg-cyan-500/20 text-cyan-400'
                                : 'bg-slate-700 text-slate-300'
                            }`}>
                            {user?.role ?? 'viewer'}
                        </span>
                    </div>
                    <div>
                        <p className="text-slate-500 mb-1">Tenant ID</p>
                        <p className="text-slate-200 font-mono text-xs">{user?.tenant_id ?? '—'}</p>
                    </div>
                </div>
            </div>

            {/* Notification Rules */}
            <div className="bg-surface border border-slate-700/50 rounded-2xl p-6">
                <div className="flex items-center justify-between mb-4">
                    <h3 className="text-lg font-semibold text-white">Notification Channels</h3>
                    <button
                        onClick={() => setShowModal(true)}
                        className="flex items-center gap-2 px-4 py-2 bg-cyan-600 hover:bg-cyan-500
              text-white text-sm font-medium rounded-xl transition-colors cursor-pointer"
                    >
                        <HiOutlinePlusCircle className="w-4 h-4" />
                        Add Rule
                    </button>
                </div>

                {loading ? (
                    <div className="flex justify-center py-8">
                        <div className="w-6 h-6 border-2 border-cyan-500 border-t-transparent rounded-full animate-spin" />
                    </div>
                ) : rules.length === 0 ? (
                    <p className="text-slate-500 text-sm py-8 text-center">
                        No notification rules configured. Click "Add Rule" to set up Email or LINE notifications.
                    </p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead>
                                <tr className="text-left text-slate-400 border-b border-slate-700/50">
                                    <th className="pb-3 font-medium">Channel</th>
                                    <th className="pb-3 font-medium">Configuration</th>
                                    <th className="pb-3 font-medium">Status</th>
                                    <th className="pb-3 font-medium">Created</th>
                                </tr>
                            </thead>
                            <tbody>
                                {rules.map((rule) => {
                                    let configDisplay = '';
                                    try {
                                        const cfg = JSON.parse(rule.config);
                                        if (rule.channel === 'email') configDisplay = cfg.to;
                                        else if (rule.channel === 'line') configDisplay = '••••' + (cfg.token?.slice(-4) ?? '');
                                    } catch {
                                        configDisplay = '—';
                                    }

                                    return (
                                        <tr key={rule.id} className="border-b border-slate-800">
                                            <td className="py-3">
                                                <span className="inline-flex items-center gap-2">
                                                    {rule.channel === 'email' ? (
                                                        <HiOutlineEnvelope className="w-4 h-4 text-amber-400" />
                                                    ) : (
                                                        <HiOutlineChatBubbleLeftRight className="w-4 h-4 text-emerald-400" />
                                                    )}
                                                    <span className="text-slate-200 capitalize">{rule.channel}</span>
                                                </span>
                                            </td>
                                            <td className="py-3 text-slate-400 font-mono text-xs">{configDisplay}</td>
                                            <td className="py-3">
                                                <span className={`px-2 py-0.5 rounded-full text-xs font-medium
                          ${rule.is_active
                                                        ? 'bg-emerald-500/20 text-emerald-400'
                                                        : 'bg-slate-700 text-slate-400'
                                                    }`}>
                                                    {rule.is_active ? 'Active' : 'Inactive'}
                                                </span>
                                            </td>
                                            <td className="py-3 text-slate-500 text-xs">{formatDate(rule.created_at)}</td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            {/* Add Rule Modal */}
            {showModal && (
                <AddRuleModal
                    onClose={() => setShowModal(false)}
                    onCreated={() => {
                        setShowModal(false);
                        fetchRules();
                    }}
                />
            )}
        </div>
    );
}

function AddRuleModal({
    onClose,
    onCreated,
}: {
    onClose: () => void;
    onCreated: () => void;
}) {
    const [channel, setChannel] = useState<'email' | 'line'>('email');
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState('');

    // Email fields
    const [to, setTo] = useState('');
    const [smtpHost, setSmtpHost] = useState('smtp.gmail.com');
    const [smtpPort, setSmtpPort] = useState(587);
    const [smtpUser, setSmtpUser] = useState('');
    const [smtpPass, setSmtpPass] = useState('');

    // LINE field
    const [lineToken, setLineToken] = useState('');

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setSaving(true);
        setError('');

        try {
            const config: EmailConfig | LineConfig =
                channel === 'email'
                    ? { to, smtp_host: smtpHost, smtp_port: smtpPort, smtp_user: smtpUser, smtp_pass: smtpPass }
                    : { token: lineToken };

            await createNotificationRule({ channel, config });
            onCreated();
        } catch {
            setError('Failed to create notification rule');
        } finally {
            setSaving(false);
        }
    };

    return (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm"
            onClick={onClose}>
            <div
                className="bg-surface border border-slate-700/50 rounded-2xl w-full max-w-lg m-4 shadow-2xl"
                onClick={(e) => e.stopPropagation()}
            >
                <div className="flex items-center justify-between p-5 border-b border-slate-700/50">
                    <h3 className="text-lg font-semibold text-white">Add Notification Rule</h3>
                    <button onClick={onClose} className="p-1 rounded-lg hover:bg-slate-700 transition-colors cursor-pointer">
                        <HiOutlineXMark className="w-5 h-5 text-slate-400" />
                    </button>
                </div>

                <form onSubmit={handleSubmit} className="p-5 space-y-4">
                    {/* Channel selector */}
                    <div>
                        <label className="block text-sm font-medium text-slate-300 mb-2">Channel</label>
                        <div className="flex gap-3">
                            <button
                                type="button"
                                onClick={() => setChannel('email')}
                                className={`flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-xl text-sm font-medium
                  transition-all cursor-pointer border
                  ${channel === 'email'
                                        ? 'bg-amber-500/10 border-amber-500/50 text-amber-400'
                                        : 'bg-slate-800 border-slate-700 text-slate-400 hover:border-slate-600'
                                    }`}
                            >
                                <HiOutlineEnvelope className="w-5 h-5" />
                                Email
                            </button>
                            <button
                                type="button"
                                onClick={() => setChannel('line')}
                                className={`flex-1 flex items-center justify-center gap-2 px-4 py-3 rounded-xl text-sm font-medium
                  transition-all cursor-pointer border
                  ${channel === 'line'
                                        ? 'bg-emerald-500/10 border-emerald-500/50 text-emerald-400'
                                        : 'bg-slate-800 border-slate-700 text-slate-400 hover:border-slate-600'
                                    }`}
                            >
                                <HiOutlineChatBubbleLeftRight className="w-5 h-5" />
                                LINE Notify
                            </button>
                        </div>
                    </div>

                    {/* Email config */}
                    {channel === 'email' && (
                        <div className="space-y-3">
                            <InputField label="To (Email)" value={to} onChange={setTo} type="email" required />
                            <InputField label="SMTP Host" value={smtpHost} onChange={setSmtpHost} required />
                            <InputField label="SMTP Port" value={String(smtpPort)} onChange={(v) => setSmtpPort(parseInt(v) || 587)} type="number" required />
                            <InputField label="SMTP User" value={smtpUser} onChange={setSmtpUser} required />
                            <InputField label="SMTP Password" value={smtpPass} onChange={setSmtpPass} type="password" required />
                        </div>
                    )}

                    {/* LINE config */}
                    {channel === 'line' && (
                        <InputField label="LINE Notify Token" value={lineToken} onChange={setLineToken} required />
                    )}

                    {error && (
                        <div className="px-4 py-3 rounded-xl bg-red-500/10 border border-red-500/30 text-red-400 text-sm">
                            {error}
                        </div>
                    )}

                    <div className="flex gap-3 pt-2">
                        <button
                            type="button"
                            onClick={onClose}
                            className="flex-1 py-2.5 bg-slate-700 hover:bg-slate-600 text-slate-300 font-medium
                rounded-xl transition-colors cursor-pointer"
                        >
                            Cancel
                        </button>
                        <button
                            type="submit"
                            disabled={saving}
                            className="flex-1 py-2.5 bg-cyan-600 hover:bg-cyan-500 disabled:opacity-50
                text-white font-medium rounded-xl transition-colors cursor-pointer"
                        >
                            {saving ? 'Saving...' : 'Save'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}

function InputField({
    label, value, onChange, type = 'text', required = false,
}: {
    label: string;
    value: string;
    onChange: (v: string) => void;
    type?: string;
    required?: boolean;
}) {
    return (
        <div>
            <label className="block text-sm font-medium text-slate-300 mb-1.5">{label}</label>
            <input
                type={type}
                value={value}
                onChange={(e) => onChange(e.target.value)}
                required={required}
                className="w-full px-4 py-2.5 bg-slate-800 border border-slate-600/50 rounded-xl
          text-white text-sm placeholder-slate-500
          focus:outline-none focus:ring-2 focus:ring-cyan-500/50 transition-all"
            />
        </div>
    );
}
