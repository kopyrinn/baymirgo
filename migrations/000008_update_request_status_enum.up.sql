-- Update request_status enum to match new values
-- First, add new enum values
ALTER TYPE request_status ADD VALUE 'pending';
ALTER TYPE request_status ADD VALUE 'active';
ALTER TYPE request_status ADD VALUE 'cancelled';
ALTER TYPE request_status ADD VALUE 'rejected';

-- Update existing records to use new status values
UPDATE requests SET status = 'pending' WHERE status = 'open';
UPDATE requests SET status = 'active' WHERE status = 'in_progress';
UPDATE requests SET status = 'cancelled' WHERE status = 'failed';

-- Note: We cannot remove old enum values in PostgreSQL without recreating the type
-- So we'll keep both old and new values for backward compatibility
