-- 启用UUID扩展
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 设备分组表
CREATE TABLE device_groups (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    parent_id UUID REFERENCES device_groups(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 设备表
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_sn VARCHAR(100) UNIQUE NOT NULL,
    device_model VARCHAR(100),
    os_version VARCHAR(50),
    manufacturer VARCHAR(100),
    imei VARCHAR(20),
    mac_address VARCHAR(17),
    status VARCHAR(20) DEFAULT 'offline',
    group_id UUID REFERENCES device_groups(id) ON DELETE SET NULL,
    last_seen_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_device_sn ON devices(device_sn);
CREATE INDEX idx_device_status ON devices(status);
CREATE INDEX idx_device_group ON devices(group_id);

-- 策略表
CREATE TABLE policies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,
    config JSONB NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 设备策略关联表
CREATE TABLE device_policies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id UUID REFERENCES devices(id) ON DELETE CASCADE,
    policy_id UUID REFERENCES policies(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'pending',
    applied_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),

    UNIQUE(device_id, policy_id)
);

CREATE INDEX idx_device_policies_device ON device_policies(device_id);
CREATE INDEX idx_device_policies_policy ON device_policies(policy_id);
