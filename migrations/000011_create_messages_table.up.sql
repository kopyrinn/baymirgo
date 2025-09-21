-- Create message_type enum
CREATE TYPE message_type AS ENUM ('text', 'file', 'image', 'system');

-- Create messages table
CREATE TABLE messages (
    id BIGSERIAL PRIMARY KEY,
    request_id BIGINT NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    sender_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    receiver_id BIGINT REFERENCES users(id) ON DELETE CASCADE, -- NULL for broadcast messages
    type message_type NOT NULL DEFAULT 'text',
    content TEXT NOT NULL CHECK (length(content) <= 5000),
    attachments JSONB DEFAULT '[]'::jsonb,
    is_read BOOLEAN NOT NULL DEFAULT false,
    read_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Create indexes for better performance
CREATE INDEX idx_messages_request_id ON messages(request_id);
CREATE INDEX idx_messages_sender_id ON messages(sender_id);
CREATE INDEX idx_messages_receiver_id ON messages(receiver_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);
CREATE INDEX idx_messages_is_read ON messages(is_read);
CREATE INDEX idx_messages_type ON messages(type);

-- Create composite index for conversation queries
CREATE INDEX idx_messages_conversation ON messages(request_id, sender_id, receiver_id, created_at);

-- Create index for unread messages
CREATE INDEX idx_messages_unread ON messages(receiver_id, is_read, created_at) WHERE is_read = false;

-- Create full-text search index for content
CREATE INDEX idx_messages_content_search ON messages USING gin(to_tsvector('english', content));

-- Add trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_messages_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_messages_updated_at
    BEFORE UPDATE ON messages
    FOR EACH ROW
    EXECUTE FUNCTION update_messages_updated_at();

-- Add constraint to ensure read_at is set when is_read is true
ALTER TABLE messages ADD CONSTRAINT messages_read_at_check 
CHECK ((is_read = false AND read_at IS NULL) OR (is_read = true));

-- Add constraint to ensure system messages have sender_id = 0
ALTER TABLE messages ADD CONSTRAINT messages_system_sender_check 
CHECK ((type != 'system') OR (type = 'system' AND sender_id = 0));
