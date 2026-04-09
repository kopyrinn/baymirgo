-- Allow engineers to create a new offer for the same request after
-- the previous one is no longer pending.
-- Keep the database-level guard that only one pending offer per
-- engineer/request pair can exist at a time.

ALTER TABLE offers
DROP CONSTRAINT IF EXISTS offers_request_id_engineer_id_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_offers_one_pending_per_engineer_request
ON offers (request_id, engineer_id)
WHERE status = 'pending';
