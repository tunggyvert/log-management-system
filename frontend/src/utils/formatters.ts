import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';

dayjs.extend(relativeTime);

export const formatDate = (date: string) =>
    dayjs(date).format('YYYY-MM-DD HH:mm:ss');

export const formatTime = (date: string) =>
    dayjs(date).format('HH:mm:ss');

export const timeAgo = (date: string) =>
    dayjs(date).fromNow();

export const formatNumber = (n: number) =>
    new Intl.NumberFormat().format(n);

export const getSeverityColor = (severity: number | string) => {
    const sev = typeof severity === 'string' ? parseInt(severity, 10) : severity;
    if (sev >= 9) return { bg: 'bg-red-500/20', text: 'text-red-400', border: 'border-red-500/50', label: 'Critical' };
    if (sev >= 7) return { bg: 'bg-orange-500/20', text: 'text-orange-400', border: 'border-orange-500/50', label: 'High' };
    if (sev >= 4) return { bg: 'bg-amber-500/20', text: 'text-amber-400', border: 'border-amber-500/50', label: 'Medium' };
    return { bg: 'bg-emerald-500/20', text: 'text-emerald-400', border: 'border-emerald-500/50', label: 'Low' };
};

export const getSeverityDot = (severity: number | string) => {
    const sev = typeof severity === 'string' ? parseInt(severity, 10) : severity;
    if (sev >= 9) return 'bg-red-500';
    if (sev >= 7) return 'bg-orange-500';
    if (sev >= 4) return 'bg-amber-500';
    return 'bg-emerald-500';
};
