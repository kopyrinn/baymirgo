-- Remove added columns from requests table
ALTER TABLE requests 
DROP COLUMN IF EXISTS priority,
DROP COLUMN IF EXISTS location,
DROP COLUMN IF EXISTS budget,
DROP COLUMN IF EXISTS deadline;
