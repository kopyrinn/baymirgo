-- Revert status values back to original
UPDATE requests SET status = 'open' WHERE status = 'pending';
UPDATE requests SET status = 'in_progress' WHERE status = 'active';
UPDATE requests SET status = 'failed' WHERE status = 'cancelled';

-- Note: Cannot remove enum values without recreating the type
