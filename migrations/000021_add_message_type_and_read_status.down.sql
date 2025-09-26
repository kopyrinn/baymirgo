-- Revert changes to messages table

-- Drop trigger and function
DROP TRIGGER IF EXISTS trigger_messages_updated_at ON messages;
DROP FUNCTION IF EXISTS update_messages_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS idx_messages_type;
DROP INDEX IF EXISTS idx_messages_is_read;
DROP INDEX IF EXISTS idx_messages_read_at;
DROP INDEX IF EXISTS idx_messages_updated_at;
DROP INDEX IF EXISTS idx_messages_unread_by_user;
DROP INDEX IF EXISTS idx_messages_request_type;

-- Remove added columns
ALTER TABLE messages 
DROP COLUMN IF EXISTS type,
DROP COLUMN IF EXISTS is_read,
DROP COLUMN IF EXISTS read_at,
DROP COLUMN IF EXISTS updated_at;

-- Restore receiver_id NOT NULL constraint
ALTER TABLE messages ALTER COLUMN receiver_id SET NOT NULL;

-- Restore check constraint for sender != receiver
ALTER TABLE messages ADD CONSTRAINT messages_sender_id_receiver_id_check 
CHECK (sender_id != receiver_id);

-- Drop message_type enum
DROP TYPE IF EXISTS message_type;
