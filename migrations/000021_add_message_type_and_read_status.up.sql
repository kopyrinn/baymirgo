-- Add missing columns to messages table for WebSocket chat functionality

-- Create message_type enum
CREATE TYPE message_type AS ENUM ('text', 'file', 'image', 'system');

-- Add missing columns to messages table
ALTER TABLE messages 
ADD COLUMN type message_type NOT NULL DEFAULT 'text',
ADD COLUMN is_read BOOLEAN NOT NULL DEFAULT false,
ADD COLUMN read_at TIMESTAMP WITH TIME ZONE,
ADD COLUMN updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP;

-- Update existing messages to have default type
UPDATE messages SET type = 'text' WHERE type IS NULL;

-- Allow receiver_id to be NULL for broadcast messages (system messages)
ALTER TABLE messages ALTER COLUMN receiver_id DROP NOT NULL;

-- Remove the check constraint that prevents sender and receiver from being the same
-- This is needed for system messages where sender_id = 0
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_sender_id_receiver_id_check;
ALTER TABLE messages DROP CONSTRAINT IF EXISTS messages_check;

-- Create index for message type
CREATE INDEX idx_messages_type ON messages(type);

-- Create index for read status
CREATE INDEX idx_messages_is_read ON messages(is_read);

-- Create index for read_at timestamp
CREATE INDEX idx_messages_read_at ON messages(read_at);

-- Create index for updated_at timestamp
CREATE INDEX idx_messages_updated_at ON messages(updated_at);

-- Create composite index for unread messages by user
CREATE INDEX idx_messages_unread_by_user ON messages(receiver_id, is_read, created_at) 
WHERE is_read = false;

-- Create composite index for request messages by type
CREATE INDEX idx_messages_request_type ON messages(request_id, type, created_at);

-- Add trigger to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_messages_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER trigger_messages_updated_at
    BEFORE UPDATE ON messages
    FOR EACH ROW
    EXECUTE FUNCTION update_messages_updated_at();
