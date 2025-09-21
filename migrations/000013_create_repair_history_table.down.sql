-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_repair_history_updated_at ON repair_history;
DROP FUNCTION IF EXISTS update_repair_history_updated_at();

-- Drop table and enums
DROP TABLE IF EXISTS repair_history;
DROP TYPE IF EXISTS repair_status;
DROP TYPE IF EXISTS repair_priority;
