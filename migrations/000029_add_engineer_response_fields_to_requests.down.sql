ALTER TABLE requests
DROP COLUMN IF EXISTS engineer_response_at,
DROP COLUMN IF EXISTS engineer_proposed_start_date,
DROP COLUMN IF EXISTS engineer_estimated_duration_hours,
DROP COLUMN IF EXISTS engineer_proposed_price,
DROP COLUMN IF EXISTS engineer_response_message;
