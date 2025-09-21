-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_messages_updated_at ON messages;
DROP FUNCTION IF EXISTS update_messages_updated_at();

-- Drop table and enum
DROP TABLE IF EXISTS messages;
DROP TYPE IF EXISTS message_type;
