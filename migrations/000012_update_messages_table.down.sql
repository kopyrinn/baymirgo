-- Revert messages table changes
DROP INDEX IF EXISTS idx_messages_unread;
DROP INDEX IF EXISTS idx_messages_conversation;
DROP INDEX IF EXISTS idx_messages_type;
DROP INDEX IF EXISTS idx_messages_is_read;

-- Remove constraints
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_read_at_check;
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_content_length_check;

-- Remove new columns
ALTER TABLE messages 
DROP COLUMN IF EXISTS type,
DROP COLUMN IF EXISTS is_read,
DROP COLUMN IF EXISTS read_at,
DROP COLUMN IF EXISTS updated_at;

-- Restore receiver_id NOT NULL constraint
ALTER TABLE messages ALTER COLUMN receiver_id SET NOT NULL;
