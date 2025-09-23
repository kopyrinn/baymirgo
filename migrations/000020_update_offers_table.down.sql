-- Revert offers table changes
-- Remove added columns and restore comment column

-- Drop indexes
DROP INDEX IF EXISTS idx_offers_estimated_duration;
DROP INDEX IF EXISTS idx_offers_start_date;
DROP INDEX IF EXISTS idx_offers_attachments;

-- Add back comment column
ALTER TABLE offers ADD COLUMN comment TEXT;

-- Copy data from description to comment
UPDATE offers SET comment = description WHERE description IS NOT NULL;

-- Drop new columns
ALTER TABLE offers 
DROP COLUMN IF EXISTS attachments,
DROP COLUMN IF EXISTS start_date,
DROP COLUMN IF EXISTS estimated_duration,
DROP COLUMN IF EXISTS description;
