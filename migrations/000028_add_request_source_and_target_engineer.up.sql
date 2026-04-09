ALTER TABLE requests
ADD COLUMN IF NOT EXISTS target_engineer_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
ADD COLUMN IF NOT EXISTS source_availability_slot_id BIGINT REFERENCES engineer_availability_slots(id) ON DELETE SET NULL,
ADD COLUMN IF NOT EXISTS request_source VARCHAR(32) NOT NULL DEFAULT 'marketplace';

UPDATE requests
SET request_source = 'marketplace'
WHERE request_source IS NULL OR request_source = '';

CREATE INDEX IF NOT EXISTS idx_requests_target_engineer_id ON requests(target_engineer_id);
CREATE INDEX IF NOT EXISTS idx_requests_source_availability_slot_id ON requests(source_availability_slot_id);
CREATE INDEX IF NOT EXISTS idx_requests_request_source ON requests(request_source);
