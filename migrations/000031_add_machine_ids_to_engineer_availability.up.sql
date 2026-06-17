ALTER TABLE engineer_availability_slots
  ADD COLUMN IF NOT EXISTS machine_ids BIGINT[] NOT NULL DEFAULT '{}';

CREATE INDEX IF NOT EXISTS idx_engineer_availability_slots_machine_ids
  ON engineer_availability_slots USING gin(machine_ids);
