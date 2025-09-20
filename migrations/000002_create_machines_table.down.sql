-- Drop machines table and related objects
DROP TRIGGER IF EXISTS update_machines_updated_at ON machines;
DROP TABLE IF EXISTS machines;