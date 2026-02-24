import { useEffect, useState } from 'react';
import { getAlerts, markAlertAsRead } from '../services/api';
import type { Alert } from '../interfaces/types';
import { formatDate, timeAgo, getSeverityColor, getSeverityDot } from '../utils/formatters';

type FilterType = 'all' | 'unread' | 'read';

export default function Alerts() {
    const [alerts, setAlerts] = useState<Alert[]>([]);
    const [loading, setLoading] = useState(true);
    const [filter, setFilter] = useState<FilterType>('all');

    const fetchAlerts = () => {
        setLoading(true);
        getAlerts()
            .then((res) => setAlerts(res.alerts ?? []))
            .catch(() => { })
            .finally(() => setLoading(false));
    };

    useEffect(() => {
        fetchAlerts();
    }, []);

    const handleMarkRead = async (id: string) => {
        try {
            await markAlertAsRead(id);
            setAlerts((prev) => prev.map((a) => (a.id === id ? { ...a, is_read: true } : a)));
        } catch {
            // silent
        }
    };

    const filtered = alerts.filter((a) => {
        if (filter === 'unread') return !a.is_read;
        if (filter === 'read') return a.is_read;
        return true;
    });

    const unreadCount = alerts.filter((a) => !a.is_read).length;

    if (loading) {
        return (
            <div className="flex items-center justify-center h-96">
                <div className="w-8 h-8 border-2 border-cyan-500 border-t-transparent rounded-full animate-spin" />
            </div>
        );
    }

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                    <h1 className="text-2xl font-bold text-white">Alerts</h1>
                    {unreadCount > 0 && (
                        <span className="px-2.5 py-0.5 bg-red-500/20 text-red-400 text-sm font-semibold rounded-full">
                            {unreadCount} Unread
                        </span>
                    )}
                </div>

                {/* Filter tabs */}
                <div className="flex bg-slate-800 rounded-xl p-1">
                    {(['all', 'unread', 'read'] as FilterType[]).map((f) => (
                        <button
                            key={f}
                            onClick={() => setFilter(f)}
                            className={`px-4 py-1.5 text-sm font-medium rounded-lg capitalize transition-all cursor-pointer
                ${filter === f
                                    ? 'bg-cyan-500/20 text-cyan-400'
                                    : 'text-slate-400 hover:text-slate-200'
                                }`}
                        >
                            {f}
                        </button>
                    ))}
                </div>
            </div>

            {/* Alert list */}
            {filtered.length === 0 ? (
                <div className="bg-surface border border-slate-700/50 rounded-2xl p-12 text-center">
                    <p className="text-slate-500">No alerts found</p>
                </div>
            ) : (
                <div className="space-y-3">
                    {filtered.map((alert) => {
                        const sev = getSeverityColor(alert.severity);
                        return (
                            <div
                                key={alert.id}
                                className={`bg-surface border rounded-2xl p-5 transition-all duration-200
                  ${alert.is_read
                                        ? 'border-slate-700/50 opacity-70'
                                        : `${sev.border} border-l-4`
                                    } hover:border-slate-600`}
                            >
                                <div className="flex items-start justify-between gap-4">
                                    <div className="flex-1 space-y-2">
                                        <div className="flex items-center gap-3">
                                            <span className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold ${sev.bg} ${sev.text}`}>
                                                <span className={`w-2 h-2 rounded-full ${getSeverityDot(alert.severity)} ${!alert.is_read ? 'animate-pulse' : ''}`} />
                                                Severity {alert.severity} · {sev.label}
                                            </span>
                                            {!alert.is_read && (
                                                <span className="text-xs text-cyan-400 font-medium">● New</span>
                                            )}
                                        </div>
                                        <h3 className="text-lg font-semibold text-white">{alert.alert_name}</h3>
                                        <p className="text-sm text-slate-400">{alert.message}</p>
                                        <p className="text-xs text-slate-500">
                                            {formatDate(alert.created_at)} · {timeAgo(alert.created_at)}
                                        </p>
                                    </div>

                                    {!alert.is_read && (
                                        <button
                                            onClick={() => handleMarkRead(alert.id)}
                                            className="px-4 py-2 bg-slate-700 hover:bg-slate-600 text-slate-300 text-sm
                        font-medium rounded-xl transition-colors whitespace-nowrap cursor-pointer"
                                        >
                                            Mark as Read ✓
                                        </button>
                                    )}
                                </div>
                            </div>
                        );
                    })}
                </div>
            )}
        </div>
    );
}
