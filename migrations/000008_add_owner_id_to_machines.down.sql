-- Remove owner_id column from machines table
-- First drop the foreign key constraint
ALTER TABLE machines DROP CONSTRAINT IF EXISTS fk_machines_owner_id;

-- Drop the index
DROP INDEX IF EXISTS idx_machines_owner_id;

-- Drop the column
ALTER TABLE machines DROP COLUMN IF EXISTS owner_id;
