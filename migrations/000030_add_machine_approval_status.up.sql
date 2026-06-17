ALTER TABLE machines
  ADD COLUMN IF NOT EXISTS approval_status VARCHAR(20) NOT NULL DEFAULT 'approved';

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'machines_approval_status_check'
  ) THEN
    ALTER TABLE machines
      ADD CONSTRAINT machines_approval_status_check
      CHECK (approval_status IN ('pending', 'approved'));
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_machines_approval_status ON machines(approval_status);
