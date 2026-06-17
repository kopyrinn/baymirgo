ALTER TABLE requests
ADD COLUMN IF NOT EXISTS engineer_response_message TEXT,
ADD COLUMN IF NOT EXISTS engineer_proposed_price NUMERIC(12,2),
ADD COLUMN IF NOT EXISTS engineer_estimated_duration_hours INTEGER,
ADD COLUMN IF NOT EXISTS engineer_proposed_start_date TIMESTAMPTZ,
ADD COLUMN IF NOT EXISTS engineer_response_at TIMESTAMPTZ;
