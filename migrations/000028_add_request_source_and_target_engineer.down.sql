DROP INDEX IF EXISTS idx_requests_request_source;
DROP INDEX IF EXISTS idx_requests_source_availability_slot_id;
DROP INDEX IF EXISTS idx_requests_target_engineer_id;

ALTER TABLE requests
DROP COLUMN IF EXISTS request_source,
DROP COLUMN IF EXISTS source_availability_slot_id,
DROP COLUMN IF EXISTS target_engineer_id;
