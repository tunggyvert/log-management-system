import axios from 'axios';
import type {
    LoginRequest,
    LoginResponse,
    DashboardResponse,
    SearchLogParams,
    PaginatedLogResponse,
    AlertsResponse,
    AlertRule,
    CreateNotificationRuleRequest,
} from '../interfaces/types';

const api = axios.create({
    baseURL: '/api',
    headers: { 'Content-Type': 'application/json' },
});

// Attach JWT token to every request
api.interceptors.request.use((config) => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
});

// Auto-redirect to login on 401
api.interceptors.response.use(
    (res) => res,
    (err) => {
        if (err.response?.status === 401) {
            localStorage.removeItem('token');
            localStorage.removeItem('user');
            window.location.href = '/login';
        }
        return Promise.reject(err);
    }
);

// ─── Auth ───
export const login = (data: LoginRequest) =>
    api.post<LoginResponse>('/login', data).then((r) => r.data);

// ─── Dashboard ───
export const getDashboard = () =>
    api.get<DashboardResponse>('/dashboard').then((r) => r.data);

// ─── Logs ───
export const searchLogs = (params: SearchLogParams) =>
    api.get<PaginatedLogResponse>('/logs/search', { params }).then((r) => r.data);

// ─── Alerts ───
export const getAlerts = () =>
    api.get<AlertsResponse>('/alerts').then((r) => r.data);

export const markAlertAsRead = (id: string) =>
    api.put(`/alerts/${id}/read`).then((r) => r.data);

// ─── Notification Rules ───
export const getNotificationRules = () =>
    api.get<{ rules: AlertRule[] }>('/alerts/notifications').then((r) => r.data);

export const createNotificationRule = (data: CreateNotificationRuleRequest) =>
    api.post('/alerts/notifications', data).then((r) => r.data);
