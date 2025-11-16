-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Users table
CREATE TABLE users (
                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                       email VARCHAR(255) UNIQUE NOT NULL,
                       password_hash VARCHAR(255) NOT NULL,
                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                       is_active BOOLEAN DEFAULT true,
                       is_email_verified BOOLEAN DEFAULT false
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_is_active ON users(is_active);

-- Subscription plans
CREATE TABLE subscription_plans (
                                    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                    name VARCHAR(100) NOT NULL,
                                    price_monthly DECIMAL(10,2) NOT NULL,
                                    max_devices INTEGER NOT NULL,
                                    bandwidth_limit_gb INTEGER,
                                    features JSONB DEFAULT '{}',
                                    is_active BOOLEAN DEFAULT true,
                                    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert default plans
INSERT INTO subscription_plans (name, price_monthly, max_devices, bandwidth_limit_gb, features) VALUES
                                                                                                    ('Free', 0.00, 1, 10, '{"ad_blocking": false, "custom_dns": false}'),
                                                                                                    ('Pro', 9.99, 5, NULL, '{"ad_blocking": true, "custom_dns": true, "priority_support": false}'),
                                                                                                    ('Enterprise', 29.99, 20, NULL, '{"ad_blocking": true, "custom_dns": true, "priority_support": true, "dedicated_ip": true}');

-- Subscriptions
CREATE TABLE subscriptions (
                               id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                               user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                               plan_id UUID NOT NULL REFERENCES subscription_plans(id),
                               status VARCHAR(50) NOT NULL CHECK (status IN ('active', 'expired', 'cancelled', 'trial')),
                               started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                               expires_at TIMESTAMP NOT NULL,
                               auto_renew BOOLEAN DEFAULT true,
                               created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_status ON subscriptions(status);
CREATE INDEX idx_subscriptions_expires_at ON subscriptions(expires_at);

-- VPN Servers
CREATE TABLE servers (
                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                         name VARCHAR(100) NOT NULL,
                         location VARCHAR(100),
                         public_key VARCHAR(44) NOT NULL,
                         endpoint VARCHAR(255) NOT NULL,
                         listen_port INTEGER NOT NULL DEFAULT 51820,
                         subnet CIDR NOT NULL,
                         is_active BOOLEAN DEFAULT true,
                         max_peers INTEGER DEFAULT 1000,
                         current_peers INTEGER DEFAULT 0,
                         created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert default server (will be updated with real keys during setup)
INSERT INTO servers (name, location, public_key, endpoint, subnet) VALUES
    ('Local-Dev', 'Development', 'placeholder_key_will_be_updated', 'localhost:51820', '10.8.0.0/24');

-- Devices
CREATE TABLE devices (
                         id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                         user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                         server_id UUID NOT NULL REFERENCES servers(id),
                         name VARCHAR(100) NOT NULL,
                         wireguard_public_key VARCHAR(44) NOT NULL UNIQUE,
                         wireguard_private_key_encrypted TEXT NOT NULL,
                         assigned_ip INET NOT NULL UNIQUE,
                         last_handshake TIMESTAMP,
                         bytes_sent BIGINT DEFAULT 0,
                         bytes_received BIGINT DEFAULT 0,
                         is_active BOOLEAN DEFAULT true,
                         created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                         updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_devices_user_id ON devices(user_id);
CREATE INDEX idx_devices_server_id ON devices(server_id);
CREATE UNIQUE INDEX idx_devices_public_key ON devices(wireguard_public_key);
CREATE INDEX idx_devices_is_active ON devices(is_active);

-- Payments
CREATE TABLE payments (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                          subscription_id UUID REFERENCES subscriptions(id),
                          amount DECIMAL(10,2) NOT NULL,
                          currency VARCHAR(3) DEFAULT 'USD',
                          status VARCHAR(50) NOT NULL CHECK (status IN ('pending', 'completed', 'failed', 'refunded')),
                          payment_method VARCHAR(50),
                          external_id VARCHAR(255),
                          metadata JSONB DEFAULT '{}',
                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_payments_user_id ON payments(user_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_created_at ON payments(created_at);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
RETURN NEW;
END;
$$ language 'plpgsql';

-- Trigger for users table
CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Trigger for devices table
CREATE TRIGGER update_devices_updated_at BEFORE UPDATE ON devices
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();