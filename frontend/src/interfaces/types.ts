// ─── Auth ───
export interface User {
    id: string;
    tenant_id: string;
    username: string;
    role: 'admin' | 'viewer';
    created_at: string;
}

export interface LoginRequest {
    username: string;
    password: string;
}

export interface LoginResponse {
    message: string;
    token: string;
    user: User;
}

// ─── Log ───
export interface Log {
    '@timestamp': string;
    tenant_id: string;
    source: string;
    event_type: string;
    severity: string;
    action: string;
    attributes: Record<string, unknown>;
    _tags: string[];
    raw_log: string;
}

export interface SearchLogParams {
    keyword?: string;
    source?: string;
    event_type?: string;
    severity?: number;
    start_time?: string;
    end_time?: string;
    page?: number;
    limit?: number;
}

export interface PaginatedLogResponse {
    data: Log[];
    total: number;
    page: number;
    limit: number;
    total_pages: number;
}

// ─── Dashboard ───
export interface TopChart {
    label: string;
    value: number;
}

export interface TimelineChart {
    time: string;
    count: number;
}

export interface DashboardResponse {
    top_ips: TopChart[];
    top_events: TopChart[];
    timeline: TimelineChart[];
}

// ─── Alert ───
export interface Alert {
    id: string;
    tenant_id: string;
    alert_name: string;
    severity: string;
    message: string;
    is_read: boolean;
    created_at: string;
}

export interface AlertsResponse {
    alerts: Alert[];
    total: number;
}

// ─── Notification Rule ───
export interface AlertRule {
    id: string;
    tenant_id: string;
    channel: 'email' | 'line';
    config: string;
    is_active: boolean;
    created_at: string;
}

export interface EmailConfig {
    to: string;
    smtp_host: string;
    smtp_port: number;
    smtp_user: string;
    smtp_pass: string;
}

export interface LineConfig {
    token: string;
}

export interface CreateNotificationRuleRequest {
    channel: 'email' | 'line';
    config: EmailConfig | LineConfig;
}
