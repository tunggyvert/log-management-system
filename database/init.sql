CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Multi-tenant
CREATE TABLE tenants(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    api_key VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- USERS
CREATE TABLE users(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'viewer')),
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- LOGS + Partitioning
CREATE TABLE logs(
    timestamp TIMESTAMPTZ NOT NULL,
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    source VARCHAR(50) NOT NULL,
    event_type VARCHAR(100) NOT NULL, -- ex. login_failed
    severity SMALLINT DEFAULT 0 CHECK (severity >= 0 AND severity <= 10),
    action VARCHAR(50),

    -- Dynamic fields to collect src_ip, user, host, cloud.region
    attributes JSONB DEFAULT '{}'::jsonb,

    _tags TEXT[],
    raw_log TEXT,

    -- Composite PK for partition with timestamp
    PRIMARY KEY (timestamp, tenant_id, source, event_type)
) PARTITION BY RANGE (timestamp);

-- INDEXES for fast graph/dashboard queries
CREATE INDEX idx_logs_tenant_time ON logs(tenant_id, timestamp DESC);
CREATE INDEX idx_logs_source_event ON logs(source, event_type);
CREATE INDEX idx_logs_attributes_gin ON logs USING GIN (attributes);

-- PARTITIONS (DEMO)
CREATE TABLE logs_2026_02 PARTITION OF logs
    FOR VALUES FROM ('2026-02-01 00:00:00Z') TO ('2026-03-01 00:00:00Z');

CREATE TABLE logs_2026_03 PARTITION OF logs
    FOR VALUES FROM ('2026-03-01 00:00:00Z') TO ('2026-04-01 00:00:00Z');

CREATE TABLE logs_2026_04 PARTITION OF logs
    FOR VALUES FROM ('2026-04-01 00:00:00Z') TO ('2026-05-01 00:00:00Z');

-- ALERTS
CREATE TABLE alerts(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    alert_name VARCHAR(255) NOT NULL,
    severity SMALLINT NOT NULL,
    message TEXT NOT NULL,
    is_read BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- ALERT RULES (Notification Channels: email, line)
CREATE TABLE alert_rules(
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    channel VARCHAR(20) NOT NULL CHECK (channel IN ('email', 'line')),
    config JSONB NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Seed: แทรก tenants ก่อน (ต้องมีก่อน users เพราะมี FK)
INSERT INTO tenants (id, name, api_key) VALUES
('11111111-1111-1111-1111-111111111111', 'Demo Company A', 'api-key-demo-a'),
('22222222-2222-2222-2222-222222222222', 'Demo Company B', 'api-key-demo-b');

-- Seed: แทรก users (bcrypt hash ของ "password123")
INSERT INTO users (tenant_id, username, password_hash, role) VALUES
('11111111-1111-1111-1111-111111111111', 'admin@demoA.com',  '$2a$10$3Iikc/tN9ACdf6gyF3Vbc.6rCwTcfagwQi3mxf6oYKJ3I8ccPcwke', 'admin'),
('11111111-1111-1111-1111-111111111111', 'viewer@demoA.com', '$2a$10$3Iikc/tN9ACdf6gyF3Vbc.6rCwTcfagwQi3mxf6oYKJ3I8ccPcwke', 'viewer'),
('22222222-2222-2222-2222-222222222222', 'admin@demoB.com',  '$2a$10$3Iikc/tN9ACdf6gyF3Vbc.6rCwTcfagwQi3mxf6oYKJ3I8ccPcwke', 'admin');
