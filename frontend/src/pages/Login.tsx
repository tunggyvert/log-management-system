import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { HiOutlineShieldCheck } from 'react-icons/hi2';
import { login } from '../services/api';
import { useAuthStore } from '../stateManage/authStore';

export default function Login() {
    const [username, setUsername] = useState('');
    const [password, setPassword] = useState('');
    const [error, setError] = useState('');
    const [loading, setLoading] = useState(false);
    const setAuth = useAuthStore((s) => s.setAuth);
    const navigate = useNavigate();

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setError('');
        setLoading(true);

        try {
            const res = await login({ username, password });
            setAuth(res.token, res.user);
            navigate('/dashboard');
        } catch {
            setError('Invalid username or password');
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="min-h-screen flex items-center justify-center bg-surface-dark relative overflow-hidden">
            {/* Background glow effects */}
            <div className="absolute top-1/4 left-1/4 w-96 h-96 bg-cyan-500/5 rounded-full blur-3xl" />
            <div className="absolute bottom-1/4 right-1/4 w-96 h-96 bg-primary/5 rounded-full blur-3xl" />

            <div className="w-full max-w-md mx-4 relative z-10">
                {/* Logo */}
                <div className="text-center mb-8">
                    <div className="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-cyan-500/10 border border-cyan-500/20 mb-4">
                        <HiOutlineShieldCheck className="w-8 h-8 text-cyan-400" />
                    </div>
                    <h1 className="text-3xl font-bold text-white">LogShield</h1>
                    <p className="text-slate-400 mt-1">Security Operations Center</p>
                </div>

                {/* Login Card */}
                <div className="bg-surface border border-slate-700/50 rounded-2xl p-8 shadow-2xl shadow-black/20">
                    <h2 className="text-xl font-semibold text-white mb-6">Sign in</h2>

                    <form onSubmit={handleSubmit} className="space-y-5">
                        <div>
                            <label className="block text-sm font-medium text-slate-300 mb-2">
                                Email
                            </label>
                            <input
                                type="email"
                                value={username}
                                onChange={(e) => setUsername(e.target.value)}
                                placeholder="admin@company.com"
                                required
                                className="w-full px-4 py-3 bg-slate-800 border border-slate-600/50 rounded-xl
                  text-white placeholder-slate-500 text-sm
                  focus:outline-none focus:ring-2 focus:ring-cyan-500/50 focus:border-cyan-500/50
                  transition-all"
                            />
                        </div>

                        <div>
                            <label className="block text-sm font-medium text-slate-300 mb-2">
                                Password
                            </label>
                            <input
                                type="password"
                                value={password}
                                onChange={(e) => setPassword(e.target.value)}
                                placeholder="••••••••"
                                required
                                minLength={6}
                                className="w-full px-4 py-3 bg-slate-800 border border-slate-600/50 rounded-xl
                  text-white placeholder-slate-500 text-sm
                  focus:outline-none focus:ring-2 focus:ring-cyan-500/50 focus:border-cyan-500/50
                  transition-all"
                            />
                        </div>

                        {error && (
                            <div className="px-4 py-3 rounded-xl bg-red-500/10 border border-red-500/30 text-red-400 text-sm">
                                {error}
                            </div>
                        )}

                        <button
                            type="submit"
                            disabled={loading}
                            className="w-full py-3 bg-cyan-600 hover:bg-cyan-500 disabled:opacity-50
                text-white font-semibold rounded-xl transition-all duration-200
                shadow-lg shadow-cyan-500/25 hover:shadow-cyan-500/40 cursor-pointer"
                        >
                            {loading ? (
                                <span className="flex items-center justify-center gap-2">
                                    <svg className="animate-spin w-4 h-4" viewBox="0 0 24 24" fill="none">
                                        <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                                        <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
                                    </svg>
                                    Signing in...
                                </span>
                            ) : (
                                'Sign in'
                            )}
                        </button>
                    </form>
                </div>

                <p className="text-center text-slate-600 text-xs mt-6">
                    Log Management System v1.0
                </p>
            </div>
        </div>
    );
}
