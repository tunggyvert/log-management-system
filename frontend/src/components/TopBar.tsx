import { useEffect, useState } from 'react';
import { HiOutlineBellAlert } from 'react-icons/hi2';
import { Link } from 'react-router-dom';
import { useAuthStore } from '../stateManage/authStore';
import { getAlerts } from '../services/api';

export default function TopBar() {
    const user = useAuthStore((s) => s.user);
    const [unreadCount, setUnreadCount] = useState(0);

    useEffect(() => {
        getAlerts()
            .then((res) => {
                const unread = res.alerts?.filter((a) => !a.is_read).length ?? 0;
                setUnreadCount(unread);
            })
            .catch(() => { });

        const interval = setInterval(() => {
            getAlerts()
                .then((res) => {
                    const unread = res.alerts?.filter((a) => !a.is_read).length ?? 0;
                    setUnreadCount(unread);
                })
                .catch(() => { });
        }, 30000);

        return () => clearInterval(interval);
    }, []);

    return (
        <header className="h-16 flex items-center justify-between px-6
      bg-slate-900/80 backdrop-blur-sm border-b border-slate-700/50 sticky top-0 z-30">
            <div>
                <h2 className="text-sm font-medium text-slate-400">
                    Security Operations Center
                </h2>
            </div>

            <div className="flex items-center gap-4">
                {/* Alert bell */}
                <Link
                    to="/alerts"
                    className="relative p-2 rounded-lg hover:bg-slate-800 transition-colors"
                >
                    <HiOutlineBellAlert className="w-5 h-5 text-slate-400" />
                    {unreadCount > 0 && (
                        <span className="absolute -top-0.5 -right-0.5 w-5 h-5 bg-red-500 rounded-full
              text-[10px] font-bold text-white flex items-center justify-center
              animate-pulse">
                            {unreadCount > 9 ? '9+' : unreadCount}
                        </span>
                    )}
                </Link>

                {/* User info */}
                <div className="flex items-center gap-3 px-3 py-1.5 rounded-lg bg-slate-800/50">
                    <div className="w-8 h-8 rounded-full bg-cyan-500/20 flex items-center justify-center">
                        <span className="text-sm font-semibold text-cyan-400">
                            {user?.username?.charAt(0).toUpperCase() ?? 'U'}
                        </span>
                    </div>
                    <div className="hidden sm:block">
                        <p className="text-sm font-medium text-slate-200 leading-tight">
                            {user?.username ?? 'User'}
                        </p>
                        <p className="text-xs text-slate-500 capitalize">{user?.role ?? 'viewer'}</p>
                    </div>
                </div>
            </div>
        </header>
    );
}
