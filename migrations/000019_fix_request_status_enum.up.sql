-- Fix request_status enum to include all required values
-- Note: This migration was applied manually due to PostgreSQL enum transaction restrictions
-- The following changes have been applied directly to the database:
-- 1. Added enum values: 'pending', 'active', 'cancelled', 'rejected'
-- 2. Updated default value to 'pending'

-- This migration file serves as documentation of the changes made
-- No actual SQL commands are executed here as they were run manually

-- Manual commands that were executed:
-- ALTER TYPE request_status ADD VALUE 'pending';
-- ALTER TYPE request_status ADD VALUE 'active';
-- ALTER TYPE request_status ADD VALUE 'cancelled';
-- ALTER TYPE request_status ADD VALUE 'rejected';
-- ALTER TABLE requests ALTER COLUMN status SET DEFAULT 'pending';
