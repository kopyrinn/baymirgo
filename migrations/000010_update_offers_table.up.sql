-- Update offers table structure to match new requirements
-- Rename comment to description
ALTER TABLE offers RENAME COLUMN comment TO description;

-- Add new columns
ALTER TABLE offers 
ADD COLUMN estimated_duration INTEGER,
ADD COLUMN start_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN attachments JSONB DEFAULT '[]'::jsonb;

-- Add constraints for new columns
ALTER TABLE offers 
ADD CONSTRAINT offers_estimated_duration_check 
CHECK (estimated_duration IS NULL OR (estimated_duration > 0 AND estimated_duration <= 8760));

-- Update description constraint
ALTER TABLE offers 
DROP CONSTRAINT IF EXISTS offers_description_check,
ADD CONSTRAINT offers_description_check 
CHECK (length(description) >= 10 AND length(description) <= 2000);

-- Add withdrawn status to enum if not exists
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_enum WHERE enumlabel = 'withdrawn' AND enumtypid = (SELECT oid FROM pg_type WHERE typname = 'offer_status')) THEN
        ALTER TYPE offer_status ADD VALUE 'withdrawn';
    END IF;
END $$;

-- Create unique constraint to prevent duplicate pending offers from same engineer for same request
DROP INDEX IF EXISTS idx_offers_unique_pending;
CREATE UNIQUE INDEX idx_offers_unique_pending 
ON offers(request_id, engineer_id) 
WHERE status = 'pending';
