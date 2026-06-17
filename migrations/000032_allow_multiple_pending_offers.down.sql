-- Restore the previous guard: one pending offer per engineer/request pair.
-- This rollback can fail if duplicates already exist.

CREATE UNIQUE INDEX IF NOT EXISTS idx_offers_one_pending_per_engineer_request
ON offers (request_id, engineer_id)
WHERE status = 'pending';
