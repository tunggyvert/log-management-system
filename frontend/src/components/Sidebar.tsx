import { NavLink, useNavigate } from 'react-router-dom';
import { useState } from 'react';
import {
    HiOutlineChartBarSquare,
    HiOutlineMagnifyingGlass,
    HiOutlineBellAlert,
    HiOutlineCog6Tooth,
    HiOutlineArrowRightOnRectangle,
    HiOutlineShieldCheck,
} from 'react-icons/hi2';
import { useAuthStore } from '../stateManage/authStore';

const navItems = [
    { to: '/dashboard', icon: HiOutlineChartBarSquare, label: 'Dashboard' },
    { to: '/explorer', icon: HiOutlineMagnifyingGlass, label: 'Explorer' },
    { to: '/alerts', icon: HiOutlineBellAlert, label: 'Alerts' },
    { to: '/settings', icon: HiOutlineCog6Tooth, label: 'Settings' },
];

export default function Sidebar() {
    const [expanded, setExpanded] = useState(false);
    const logout = useAuthStore((s) => s.logout);
    const navigate = useNavigate();

    const handleLogout = () => {
        logout();
        navigate('/login');
    };

    return (
        <aside
            onMouseEnter={() => setExpanded(true)}
            onMouseLeave={() => setExpanded(false)}
            className={`fixed left-0 top-0 h-screen z-40 flex flex-col
        bg-slate-900 border-r border-slate-700/50
        transition-all duration-300 ease-in-out
        ${expanded ? 'w-56' : 'w-16'}`}
        >
            {/* Logo */}
            <div className="flex items-center gap-3 px-4 h-16 border-b border-slate-700/50">
                <HiOutlineShieldCheck className="w-8 h-8 text-cyan-400 shrink-0" />
                <span
                    className={`text-lg font-bold text-cyan-400 whitespace-nowrap overflow-hidden transition-all duration-300
            ${expanded ? 'opacity-100 w-auto' : 'opacity-0 w-0'}`}
                >
                    LogShield
                </span>
            </div>

            {/* Navigation */}
            <nav className="flex-1 flex flex-col gap-1 p-2 mt-2">
                {navItems.map(({ to, icon: Icon, label }) => (
                    <NavLink
                        key={to}
                        to={to}
                        className={({ isActive }) =>
                            `flex items-center gap-3 px-3 py-2.5 rounded-lg transition-all duration-200
              ${isActive
                                ? 'bg-cyan-500/15 text-cyan-400'
                                : 'text-slate-400 hover:bg-slate-800 hover:text-slate-200'
                            }`
                        }
                    >
                        <Icon className="w-5 h-5 shrink-0" />
                        <span
                            className={`text-sm font-medium whitespace-nowrap overflow-hidden transition-all duration-300
                ${expanded ? 'opacity-100 w-auto' : 'opacity-0 w-0'}`}
                        >
                            {label}
                        </span>
                    </NavLink>
                ))}
            </nav>

            {/* Logout */}
            <div className="p-2 border-t border-slate-700/50">
                <button
                    onClick={handleLogout}
                    className="flex items-center gap-3 px-3 py-2.5 w-full rounded-lg
            text-slate-400 hover:bg-red-500/10 hover:text-red-400 transition-all duration-200 cursor-pointer"
                >
                    <HiOutlineArrowRightOnRectangle className="w-5 h-5 shrink-0" />
                    <span
                        className={`text-sm font-medium whitespace-nowrap overflow-hidden transition-all duration-300
              ${expanded ? 'opacity-100 w-auto' : 'opacity-0 w-0'}`}
                    >
                        Logout
                    </span>
                </button>
            </div>
        </aside>
    );
}
