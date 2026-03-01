-- Seed an initial admin user (password: admin123)
-- bcrypt hash of "admin123"
INSERT INTO users (email, username, password_hash, full_name, role)
VALUES (
    'admin@goblog.com',
    'admin',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
    'System Admin',
    'admin'
) ON CONFLICT (email) DO NOTHING;
