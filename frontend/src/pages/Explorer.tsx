import { useEffect, useState, useCallback } from 'react';
import { HiOutlineMagnifyingGlass, HiOutlineXMark } from 'react-icons/hi2';
import { searchLogs } from '../services/api';
import type { Log, PaginatedLogResponse, SearchLogParams } from '../interfaces/types';
import { formatDate, getSeverityColor, getSeverityDot } from '../utils/formatters';

export default function Explorer() {
    const [result, setResult] = useState<PaginatedLogResponse | null>(null);
    const [loading, setLoading] = useState(true);
    const [selectedLog, setSelectedLog] = useState<Log | null>(null);

    // Filters
    const [keyword, setKeyword] = useState('');
    const [source, setSource] = useState('');
    const [eventType, setEventType] = useState('');
    const [severity, setSeverity] = useState('');
    const [startTime, setStartTime] = useState('');
    const [endTime, setEndTime] = useState('');
    const [page, setPage] = useState(1);
    const limit = 20;

    const fetchLogs = useCallback(() => {
        setLoading(true);
        const params: SearchLogParams = { page, limit };
        if (keyword) params.keyword = keyword;
        if (source) params.source = source;
        if (eventType) params.event_type = eventType;
        if (severity) params.severity = parseInt(severity);
        if (startTime) params.start_time = new Date(startTime).toISOString();
        if (endTime) params.end_time = new Date(endTime).toISOString();

        searchLogs(params)
            .then(setResult)
            .catch(() => { })
            .finally(() => setLoading(false));
    }, [keyword, source, eventType, severity, startTime, endTime, page]);

    useEffect(() => {
        fetchLogs();
    }, [fetchLogs]);

    const handleSearch = (e: React.FormEvent) => {
        e.preventDefault();
        setPage(1);
        fetchLogs();
    };

    const clearFilters = () => {
        setKeyword('');
        setSource('');
        setEventType('');
        setSeverity('');
        setStartTime('');
        setEndTime('');
        setPage(1);
    };

    return (
        <div className="space-y-6">
            <h1 className="text-2xl font-bold text-white">Log Explorer</h1>

            {/* Search & Filters */}
            <form onSubmit={handleSearch} className="bg-surface border border-slate-700/50 rounded-2xl p-5 space-y-4">
                {/* Search bar */}
                <div className="flex gap-3">
                    <div className="relative flex-1">
                        <HiOutlineMagnifyingGlass className="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-500" />
                        <input
                            type="text"
                            value={keyword}
                            onChange={(e) => setKeyword(e.target.value)}
                            placeholder="Search keyword in logs..."
                            className="w-full pl-10 pr-4 py-2.5 bg-slate-800 border border-slate-600/50 rounded-xl
                text-white placeholder-slate-500 text-sm
                focus:outline-none focus:ring-2 focus:ring-cyan-500/50"
                        />
                    </div>
                    <button
                        type="submit"
                        className="px-5 py-2.5 bg-cyan-600 hover:bg-cyan-500 text-white text-sm font-medium
              rounded-xl transition-colors cursor-pointer"
                    >
                        Search
                    </button>
                    <button
                        type="button"
                        onClick={clearFilters}
                        className="px-4 py-2.5 bg-slate-700 hover:bg-slate-600 text-slate-300 text-sm
              rounded-xl transition-colors cursor-pointer"
                    >
                        Clear
                    </button>
                </div>

                {/* Filters row */}
                <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
                    <select
                        value={source}
                        onChange={(e) => { setSource(e.target.value); setPage(1); }}
                        className="px-3 py-2 bg-slate-800 border border-slate-600/50 rounded-xl
              text-sm text-slate-300 focus:outline-none focus:ring-2 focus:ring-cyan-500/50"
                    >
                        <option value="">All Sources</option>
                        <option value="syslog">Syslog</option>
                        <option value="windows">Windows</option>
                        <option value="aws">AWS CloudTrail</option>
                        <option value="m365">Microsoft 365</option>
                        <option value="crowdstrike">CrowdStrike</option>
                    </select>

                    <input
                        type="text"
                        value={eventType}
                        onChange={(e) => { setEventType(e.target.value); setPage(1); }}
                        placeholder="Event Type"
                        className="px-3 py-2 bg-slate-800 border border-slate-600/50 rounded-xl
              text-sm text-slate-300 placeholder-slate-500 focus:outline-none focus:ring-2 focus:ring-cyan-500/50"
                    />

                    <select
                        value={severity}
                        onChange={(e) => { setSeverity(e.target.value); setPage(1); }}
                        className="px-3 py-2 bg-slate-800 border border-slate-600/50 rounded-xl
              text-sm text-slate-300 focus:outline-none focus:ring-2 focus:ring-cyan-500/50"
                    >
                        <option value="">All Severities</option>
                        {[...Array(10)].map((_, i) => (
                            <option key={i + 1} value={i + 1}>{i + 1}</option>
                        ))}
                    </select>

                    <input
                        type="datetime-local"
                        value={startTime}
                        onChange={(e) => { setStartTime(e.target.value); setPage(1); }}
                        className="px-3 py-2 bg-slate-800 border border-slate-600/50 rounded-xl
              text-sm text-slate-300 focus:outline-none focus:ring-2 focus:ring-cyan-500/50"
                    />
                    <input
                        type="datetime-local"
                        value={endTime}
                        onChange={(e) => { setEndTime(e.target.value); setPage(1); }}
                        className="px-3 py-2 bg-slate-800 border border-slate-600/50 rounded-xl
              text-sm text-slate-300 focus:outline-none focus:ring-2 focus:ring-cyan-500/50"
                    />
                </div>
            </form>

            {/* Results info */}
            <div className="flex items-center justify-between text-sm text-slate-400">
                <span>
                    {result ? `Showing ${((result.page - 1) * result.limit) + 1}–${Math.min(result.page * result.limit, result.total)} of ${result.total} results` : ''}
                </span>
            </div>

            {/* Log Table */}
            <div className="bg-surface border border-slate-700/50 rounded-2xl overflow-hidden">
                {loading ? (
                    <div className="flex items-center justify-center h-48">
                        <div className="w-6 h-6 border-2 border-cyan-500 border-t-transparent rounded-full animate-spin" />
                    </div>
                ) : (
                    <div className="overflow-x-auto">
                        <table className="w-full text-sm">
                            <thead>
                                <tr className="text-left text-slate-400 bg-slate-800/50">
                                    <th className="px-4 py-3 font-medium">Timestamp</th>
                                    <th className="px-4 py-3 font-medium">Source</th>
                                    <th className="px-4 py-3 font-medium">Event Type</th>
                                    <th className="px-4 py-3 font-medium">Sev</th>
                                    <th className="px-4 py-3 font-medium">Action</th>
                                    <th className="px-4 py-3 font-medium">Raw Log</th>
                                </tr>
                            </thead>
                            <tbody>
                                {result?.data?.map((log, i) => {
                                    const sev = getSeverityColor(log.severity);
                                    return (
                                        <tr
                                            key={i}
                                            onClick={() => setSelectedLog(log)}
                                            className="border-t border-slate-800 hover:bg-slate-800/50 cursor-pointer transition-colors"
                                        >
                                            <td className="px-4 py-3 text-slate-300 whitespace-nowrap font-mono text-xs">
                                                {formatDate(log['@timestamp'])}
                                            </td>
                                            <td className="px-4 py-3">
                                                <span className="px-2 py-0.5 rounded-md bg-slate-700 text-slate-300 text-xs">
                                                    {log.source}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-slate-200">{log.event_type}</td>
                                            <td className="px-4 py-3">
                                                <span className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium ${sev.bg} ${sev.text}`}>
                                                    <span className={`w-1.5 h-1.5 rounded-full ${getSeverityDot(log.severity)}`} />
                                                    {log.severity}
                                                </span>
                                            </td>
                                            <td className="px-4 py-3 text-slate-300">{log.action}</td>
                                            <td className="px-4 py-3 text-slate-500 max-w-xs truncate font-mono text-xs">
                                                {log.raw_log}
                                            </td>
                                        </tr>
                                    );
                                })}
                                {(!result?.data || result.data.length === 0) && (
                                    <tr>
                                        <td colSpan={6} className="px-4 py-12 text-center text-slate-500">
                                            No logs found
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                )}
            </div>

            {/* Pagination */}
            {result && result.total_pages > 1 && (
                <div className="flex items-center justify-center gap-2">
                    <button
                        disabled={page <= 1}
                        onClick={() => setPage((p) => p - 1)}
                        className="px-4 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm
              text-slate-300 hover:bg-slate-700 disabled:opacity-30 disabled:cursor-not-allowed
              transition-colors cursor-pointer"
                    >
                        ← Prev
                    </button>
                    <span className="text-sm text-slate-400 px-4">
                        Page {result.page} of {result.total_pages}
                    </span>
                    <button
                        disabled={page >= result.total_pages}
                        onClick={() => setPage((p) => p + 1)}
                        className="px-4 py-2 bg-slate-800 border border-slate-700 rounded-lg text-sm
              text-slate-300 hover:bg-slate-700 disabled:opacity-30 disabled:cursor-not-allowed
              transition-colors cursor-pointer"
                    >
                        Next →
                    </button>
                </div>
            )}

            {/* Log Detail Modal */}
            {selectedLog && (
                <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 backdrop-blur-sm"
                    onClick={() => setSelectedLog(null)}>
                    <div
                        className="bg-surface border border-slate-700/50 rounded-2xl w-full max-w-2xl max-h-[80vh]
              overflow-y-auto m-4 shadow-2xl"
                        onClick={(e) => e.stopPropagation()}
                    >
                        <div className="flex items-center justify-between p-5 border-b border-slate-700/50">
                            <h3 className="text-lg font-semibold text-white">Log Detail</h3>
                            <button
                                onClick={() => setSelectedLog(null)}
                                className="p-1 rounded-lg hover:bg-slate-700 transition-colors cursor-pointer"
                            >
                                <HiOutlineXMark className="w-5 h-5 text-slate-400" />
                            </button>
                        </div>
                        <div className="p-5 space-y-4">
                            <div className="grid grid-cols-2 gap-4 text-sm">
                                <InfoRow label="Timestamp" value={formatDate(selectedLog['@timestamp'])} />
                                <InfoRow label="Source" value={selectedLog.source} />
                                <InfoRow label="Event Type" value={selectedLog.event_type} />
                                <InfoRow label="Severity" value={selectedLog.severity} />
                                <InfoRow label="Action" value={selectedLog.action} />
                                <InfoRow label="Tags" value={selectedLog._tags?.join(', ') || '—'} />
                            </div>

                            <div>
                                <p className="text-sm font-medium text-slate-400 mb-2">Attributes</p>
                                <pre className="p-4 bg-slate-800 rounded-xl text-xs text-cyan-300 overflow-x-auto font-mono">
                                    {JSON.stringify(selectedLog.attributes, null, 2)}
                                </pre>
                            </div>

                            <div>
                                <p className="text-sm font-medium text-slate-400 mb-2">Raw Log</p>
                                <pre className="p-4 bg-slate-800 rounded-xl text-xs text-slate-300 overflow-x-auto
                  font-mono break-all whitespace-pre-wrap">
                                    {selectedLog.raw_log}
                                </pre>
                            </div>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

function InfoRow({ label, value }: { label: string; value: string }) {
    return (
        <div>
            <p className="text-slate-500 text-xs mb-0.5">{label}</p>
            <p className="text-slate-200">{value}</p>
        </div>
    );
}
