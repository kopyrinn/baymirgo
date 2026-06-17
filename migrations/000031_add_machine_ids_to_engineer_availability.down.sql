DROP INDEX IF EXISTS idx_engineer_availability_slots_machine_ids;

ALTER TABLE engineer_availability_slots
  DROP COLUMN IF EXISTS machine_ids;
