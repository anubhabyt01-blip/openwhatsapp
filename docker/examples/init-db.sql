-- Evolution GO database initialization script

-- Create database for authentication
CREATE DATABASE evogo_auth;

-- Create database for user data
CREATE DATABASE evogo_users;

-- Confirmation message
SELECT 'Databases evogo_auth and evogo_users created successfully!' as message;
