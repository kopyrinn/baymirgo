-- Update messages table structure to match new requirements

-- Add new columns
ALTER TABLE messages 
ADD COLUMN type message_type DEFAULT 'text',
ADD COLUMN is_read BOOLEAN DEFAULT false,
ADD COLUMN read_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

-- Update existing data
UPDATE messages SET 
    type = 'text',
    is_read = false,
    updated_at = NOW()
WHERE type IS NULL;

-- Make type column NOT NULL
ALTER TABLE messages ALTER COLUMN type SET NOT NULL;
ALTER TABLE messages ALTER COLUMN is_read SET NOT NULL;
ALTER TABLE messages ALTER COLUMN updated_at SET NOT NULL;

-- Allow receiver_id to be NULL for broadcast messages
ALTER TABLE messages ALTER COLUMN receiver_id DROP NOT NULL;

-- Add content length constraint
ALTER TABLE messages ADD CONSTRAINT messages_content_length_check 
CHECK (length(content) <= 5000);

-- Create missing indexes
CREATE INDEX IF NOT EXISTS idx_messages_is_read ON messages(is_read);
CREATE INDEX IF NOT EXISTS idx_messages_type ON messages(type);

-- Update conversation index to include sender_id and receiver_id
DROP INDEX IF EXISTS idx_messages_conversation;
CREATE INDEX idx_messages_conversation ON messages(request_id, sender_id, receiver_id, created_at);

-- Create index for unread messages
CREATE INDEX IF NOT EXISTS idx_messages_unread ON messages(receiver_id, is_read, created_at) WHERE is_read = false;

-- Add constraints
ALTER TABLE messages ADD CONSTRAINT messages_read_at_check 
CHECK ((is_read = false AND read_at IS NULL) OR (is_read = true));

-- Add constraint for system messages (sender_id = 0 for system messages)
-- First, we need to handle existing data that might violate this
-- For now, we'll skip this constraint as it requires special handling of system messages
