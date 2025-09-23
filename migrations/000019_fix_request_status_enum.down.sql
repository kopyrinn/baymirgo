-- Revert request_status enum changes
-- Note: PostgreSQL doesn't allow removing enum values easily
-- This migration will revert data changes but not enum structure

-- Revert default value back to 'open'
ALTER TABLE requests ALTER COLUMN status SET DEFAULT 'open';

-- Revert any 'pending' status back to 'open'
UPDATE requests SET status = 'open' WHERE status = 'pending';

-- Revert any 'active' status back to 'in_progress'  
UPDATE requests SET status = 'in_progress' WHERE status = 'active';

-- Revert any 'cancelled' status back to 'failed'
UPDATE requests SET status = 'failed' WHERE status = 'cancelled';

-- Revert any 'rejected' status back to 'failed'
UPDATE requests SET status = 'failed' WHERE status = 'rejected';

-- Note: The enum values themselves cannot be easily removed without recreating the type
-- which would require dropping and recreating all dependent objects
