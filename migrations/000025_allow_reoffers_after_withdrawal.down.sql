-- Roll back to the original uniqueness rule across all offer statuses.
-- Note: this rollback can fail if multiple historical offers already
-- exist for the same engineer/request pair.

DROP INDEX IF EXISTS idx_offers_one_pending_per_engineer_request;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'offers_request_id_engineer_id_key'
    ) THEN
        ALTER TABLE offers
        ADD CONSTRAINT offers_request_id_engineer_id_key UNIQUE (request_id, engineer_id);
    END IF;
END $$;
