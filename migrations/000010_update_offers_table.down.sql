-- Revert offers table changes
DROP INDEX IF EXISTS idx_offers_unique_pending;

-- Remove new columns
ALTER TABLE offers 
DROP COLUMN IF EXISTS estimated_duration,
DROP COLUMN IF EXISTS start_date,
DROP COLUMN IF EXISTS attachments;

-- Rename description back to comment
ALTER TABLE offers RENAME COLUMN description TO comment;

-- Note: Cannot remove enum values without recreating the type
