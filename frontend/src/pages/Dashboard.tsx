import { useEffect, useState } from 'react';
import {
    AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer,
    BarChart, Bar, PieChart, Pie, Cell,
} from 'recharts';
import {
    HiOutlineDocumentText,
    HiOutlineBellAlert,
    HiOutlineServerStack,
    HiOutlineExclamationTriangle,
} from 'react-icons/hi2';
import { getDashboard, getAlerts } from '../services/api';
import type { DashboardResponse, Alert } from '../interfaces/types';
import { formatTime, getSeverityColor, getSeverityDot, formatNumber } from '../utils/formatters';

const PIE_COLORS = ['#06b6d4', '#10b981', '#f59e0b', '#f97316', '#ef4444', '#8b5cf6', '#ec4899'];

export default function Dashboard() {
    const [data, setData] = useState<DashboardResponse | null>(null);
    const [alerts, setAlerts] = useState<Alert[]>([]);
    const [loading, setLoading] = useState(true);

    useEffect(() => {
        Promise.all([getDashboard(), getAlerts()])
            .then(([dashboard, alertRes]) => {
                setData(dashboard);
                setAlerts(alertRes.alerts?.slice(0, 5) ?? []);
            })
            .catch(() => { })
            .finally(() => setLoading(false));
    }, []);

    const totalLogs = data?.timeline?.reduce((s, t) => s + t.count, 0) ?? 0;
    const unreadAlerts = alerts.filter((a) => !a.is_read).length;
    const topSource = data?.top_events?.[0]?.label ?? '—';
    const criticalCount = alerts.filter((a) => parseInt(a.severity) >= 9).length;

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
                <h1 className="text-2xl font-bold text-white">Dashboard Overview</h1>
                <span className="text-sm text-slate-400">Last 24 hours</span>
            </div>

            {/* Stat Cards */}
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
                <StatCard
                    icon={<HiOutlineDocumentText className="w-6 h-6" />}
                    label="Total Logs"
                    value={formatNumber(totalLogs)}
                    color="text-cyan-400"
                    bgColor="bg-cyan-500/10"
                />
                <StatCard
                    icon={<HiOutlineBellAlert className="w-6 h-6" />}
                    label="Active Alerts"
                    value={String(unreadAlerts)}
                    color="text-red-400"
                    bgColor="bg-red-500/10"
                    sub={unreadAlerts > 0 ? `${unreadAlerts} unread` : undefined}
                />
                <StatCard
                    icon={<HiOutlineServerStack className="w-6 h-6" />}
                    label="Top Source"
                    value={topSource}
                    color="text-emerald-400"
                    bgColor="bg-emerald-500/10"
                />
                <StatCard
                    icon={<HiOutlineExclamationTriangle className="w-6 h-6" />}
                    label="Critical Events"
                    value={String(criticalCount)}
                    color="text-orange-400"
                    bgColor="bg-orange-500/10"
                />
            </div>

            {/* Timeline Chart */}
            <div className="bg-surface border border-slate-700/50 rounded-2xl p-6">
                <h3 className="text-lg font-semibold text-white mb-4">Log Volume Timeline</h3>
                <ResponsiveContainer width="100%" height={280}>
                    <AreaChart data={data?.timeline ?? []}>
                        <defs>
                            <linearGradient id="colorCount" x1="0" y1="0" x2="0" y2="1">
                                <stop offset="5%" stopColor="#06b6d4" stopOpacity={0.3} />
                                <stop offset="95%" stopColor="#06b6d4" stopOpacity={0} />
                            </linearGradient>
                        </defs>
                        <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                        <XAxis
                            dataKey="time"
                            tickFormatter={(v) => formatTime(v)}
                            stroke="#64748b"
                            tick={{ fontSize: 12 }}
                        />
                        <YAxis stroke="#64748b" tick={{ fontSize: 12 }} />
                        <Tooltip
                            contentStyle={{
                                backgroundColor: '#1e293b',
                                border: '1px solid #334155',
                                borderRadius: '12px',
                                color: '#f1f5f9',
                            }}
                            labelFormatter={(v) => formatTime(v)}
                        />
                        <Area
                            type="monotone"
                            dataKey="count"
                            stroke="#06b6d4"
                            strokeWidth={2}
                            fill="url(#colorCount)"
                        />
                    </AreaChart>
                </ResponsiveContainer>
            </div>

            {/* Top IPs + Top Events */}
            <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
                {/* Top IPs */}
                <div className="bg-surface border border-slate-700/50 rounded-2xl p-6">
                    <h3 className="text-lg font-semibold text-white mb-4">Top Source IPs</h3>
                    <ResponsiveContainer width="100%" height={300}>
                        <BarChart data={data?.top_ips?.slice(0, 10) ?? []} layout="vertical">
                            <CartesianGrid strokeDasharray="3 3" stroke="#334155" />
                            <XAxis type="number" stroke="#64748b" tick={{ fontSize: 12 }} />
                            <YAxis
                                dataKey="label"
                                type="category"
                                width={120}
                                stroke="#64748b"
                                tick={{ fontSize: 11 }}
                            />
                            <Tooltip
                                contentStyle={{
                                    backgroundColor: '#1e293b',
                                    border: '1px solid #334155',
                                    borderRadius: '12px',
                                    color: '#f1f5f9',
                                }}
                            />
                            <Bar dataKey="value" fill="#06b6d4" radius={[0, 6, 6, 0]} />
                        </BarChart>
                    </ResponsiveContainer>
                </div>

                {/* Top Events */}
                <div className="bg-surface border border-slate-700/50 rounded-2xl p-6">
                    <h3 className="text-lg font-semibold text-white mb-4">Top Event Types</h3>
                    <ResponsiveContainer width="100%" height={300}>
                        <PieChart>
                            <Pie
                                data={data?.top_events?.slice(0, 7) ?? []}
                                dataKey="value"
                                nameKey="label"
                                cx="50%"
                                cy="50%"
                                innerRadius={60}
                                outerRadius={110}
                                paddingAngle={3}
                                stroke="none"
                            >
                                {data?.top_events?.slice(0, 7).map((_, i) => (
                                    <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                                ))}
                            </Pie>
                            <Tooltip
                                contentStyle={{
                                    backgroundColor: '#1e293b',
                                    border: '1px solid #334155',
                                    borderRadius: '12px',
                                    color: '#f1f5f9',
                                }}
                            />
                        </PieChart>
                    </ResponsiveContainer>
                    {/* Legend */}
                    <div className="flex flex-wrap gap-3 mt-2 justify-center">
                        {data?.top_events?.slice(0, 7).map((e, i) => (
                            <div key={i} className="flex items-center gap-1.5 text-xs text-slate-300">
                                <span
                                    className="w-2.5 h-2.5 rounded-full"
                                    style={{ backgroundColor: PIE_COLORS[i % PIE_COLORS.length] }}
                                />
                                {e.label}
                            </div>
                        ))}
                    </div>
                </div>
            </div>

            {/* Recent Alerts */}
            <div className="bg-surface border border-slate-700/50 rounded-2xl p-6">
                <div className="flex items-center justify-between mb-4">
                    <h3 className="text-lg font-semibold text-white">Recent Alerts</h3>
                    <a href="/alerts" className="text-sm text-cyan-400 hover:text-cyan-300 transition-colors">
                        View all →
                    </a>
                </div>
                {alerts.length === 0 ? (
                    <p className="text-slate-500 text-sm py-4 text-center">No alerts found</p>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead>
                                <tr className="text-left text-slate-400 border-b border-slate-700/50">
                                    <th className="pb-3 font-medium">Time</th>
                                    <th className="pb-3 font-medium">Severity</th>
                                    <th className="pb-3 font-medium">Alert</th>
                                    <th className="pb-3 font-medium">Status</th>
                                </tr>
                            </thead>
                            <tbody>
                                {alerts.map((alert) => {
                                    const sev = getSeverityColor(alert.severity);
                                    return (
                                        <tr key={alert.id} className="border-b border-slate-800 hover:bg-slate-800/50">
                                            <td className="py-3 text-slate-300">{formatTime(alert.created_at)}</td>
                                            <td className="py-3">
                                                <span className={`inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-xs font-medium ${sev.bg} ${sev.text}`}>
                                                    <span className={`w-1.5 h-1.5 rounded-full ${getSeverityDot(alert.severity)}`} />
                                                    {alert.severity}
                                                </span>
                                            </td>
                                            <td className="py-3 text-white font-medium">{alert.alert_name}</td>
                                            <td className="py-3">
                                                {alert.is_read ? (
                                                    <span className="text-slate-500 text-xs">✓ Read</span>
                                                ) : (
                                                    <span className="text-cyan-400 text-xs font-medium">● Unread</span>
                                                )}
                                            </td>
                                        </tr>
                                    );
                                })}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>
        </div>
    );
}

// ─── Stat Card Component ───
function StatCard({
    icon, label, value, color, bgColor, sub,
}: {
    icon: React.ReactNode;
    label: string;
    value: string;
    color: string;
    bgColor: string;
    sub?: string;
}) {
    return (
        <div className="bg-surface border border-slate-700/50 rounded-2xl p-5
      hover:border-slate-600/80 transition-all duration-300 group">
            <div className="flex items-center gap-4">
                <div className={`p-3 rounded-xl ${bgColor} ${color} group-hover:scale-110 transition-transform`}>
                    {icon}
                </div>
                <div>
                    <p className="text-sm text-slate-400">{label}</p>
                    <p className={`text-2xl font-bold ${color}`}>{value}</p>
                    {sub && <p className="text-xs text-slate-500 mt-0.5">{sub}</p>}
                </div>
            </div>
        </div>
    );
}
