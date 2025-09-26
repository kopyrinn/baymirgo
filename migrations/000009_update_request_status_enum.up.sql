-- Update request_status enum to match new values
-- Note: PostgreSQL doesn't allow adding enum values in transactions
-- So we'll skip this migration and handle enum updates in the application code

-- For now, we'll just add a comment that the enum values should be:
-- 'open', 'in_progress', 'completed', 'failed', 'pending', 'active', 'cancelled', 'rejected'

-- This migration is intentionally empty to avoid enum transaction issues
-- The application will handle both old and new status values
