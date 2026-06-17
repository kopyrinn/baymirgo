DROP INDEX IF EXISTS idx_machines_approval_status;

ALTER TABLE machines
  DROP CONSTRAINT IF EXISTS machines_approval_status_check;

ALTER TABLE machines
  DROP COLUMN IF EXISTS approval_status;
